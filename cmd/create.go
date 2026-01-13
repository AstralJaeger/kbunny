package cmd

import (
	"fmt"
	"strings"

	"kbunny/pkg/scaffold"
	"kbunny/pkg/validator"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	createName         string
	createRoot         string
	createType         string
	createNamespace    string
	createOwner        string
	createTeam         string
	createService      string
	createTier         string
	createChartRepo    string
	createChartRepoURL string
	createChartName    string
	createChartVer     string
	createOverlays     string
	createOverlaySet   string
	createForce        bool
	createDryRun       bool
	createExtraLabels  []string
	createInteractive  bool
)

var createCmd = &cobra.Command{
	Use:     "create",
	Aliases: []string{"new"},
	Short:   "Scaffold a sub-project directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Resolve Precedence
		resolve := func(flagName, cfgKey string, flagVal string) string {
			if cmd.Flags().Changed(flagName) {
				return flagVal
			}
			if viper.IsSet(cfgKey) {
				return viper.GetString(cfgKey)
			}
			return flagVal
		}

		root := resolve("root", "defaultRoot", createRoot)
		owner := resolve("owner", "owner", createOwner)
		team := resolve("team", "team", createTeam)

		pType := createType
		if !cmd.Flags().Changed("type") {
			if viper.IsSet("type") {
				pType = viper.GetString("type")
			}
		}

		// Overlays configuration
		var overlays []string
		// Load default available overlays from config to filter against
		defaultOverlays := viper.GetStringSlice("overlaySets")
		if len(defaultOverlays) == 0 {
			// Fallback if config is empty
			defaultOverlays = []string{"onprem-1", "onprem-2", "onprem-3", "cloud-1", "cloud-2", "cloud-3"}
		}

		// Interactive Prompting
		if createInteractive {
			// Step 0: Resolve defaults correctly
			if root == "" {
				root = "manifests"
			}
			if pType == "" {
				pType = "raw"
			}
			// If overlays not changed via flags, use defaults (all)
			var currentOverlays []string
			if cmd.Flags().Changed("overlays") {
				parts := strings.Split(createOverlays, ",")
				for _, p := range parts {
					if trim := strings.TrimSpace(p); trim != "" {
						currentOverlays = append(currentOverlays, trim)
					}
				}
			} else {
				currentOverlays = defaultOverlays // pre-select all defaults
			}

			// Step 1: Ask Name first to populate Service default
			ns := struct{ Name string }{}
			if err := survey.Ask([]*survey.Question{
				{
					Name:     "name",
					Prompt:   &survey.Input{Message: "Project Name:", Default: createName},
					Validate: survey.Required,
				},
			}, &ns); err != nil {
				return err
			}
			createName = ns.Name

			// Step 2: Ask the rest
			// Default Service to Name
			defService := createService
			if defService == "" {
				defService = createName
			}

			answers := struct {
				Root      string
				Type      string
				Namespace string
				Owner     string
				Team      string
				Service   string
				Tier      string
				Overlays  []string
			}{}

			qs := []*survey.Question{
				{
					Name:   "root",
					Prompt: &survey.Input{Message: "Root Directory:", Default: root},
				},
				{
					Name: "type",
					Prompt: &survey.Select{
						Message: "Project Type:",
						Options: []string{"raw", "helm"}, // Removed kustomize, renamed helmfile->helm
						Default: func() string {
							if pType == "kustomize" {
								return "raw"
							}
							if pType == "helmfile" {
								return "helm"
							}
							return pType
						}(),
					},
				},
				{
					Name:   "namespace",
					Prompt: &survey.Input{Message: "Namespace:", Default: createNamespace},
				},
				{
					Name:     "owner",
					Prompt:   &survey.Input{Message: "Owner Slug:", Default: owner},
					Validate: survey.Required,
				},
				{
					Name:     "team",
					Prompt:   &survey.Input{Message: "Team Name:", Default: team},
					Validate: survey.Required,
				},
				{
					Name:   "service",
					Prompt: &survey.Input{Message: "Service Name:", Default: defService},
				},
				{
					Name: "tier",
					Prompt: &survey.Select{
						Message: "Tier:",
						Options: []string{"0", "1", "2"},
						Default: createTier,
					},
				},
				{
					Name: "overlays",
					Prompt: &survey.MultiSelect{
						Message: "Overlays:",
						Options: defaultOverlays,
						Default: currentOverlays,
					},
				},
			}

			if err := survey.Ask(qs, &answers); err != nil {
				return err
			}

			// Update values
			root = answers.Root
			pType = answers.Type
			createNamespace = answers.Namespace
			owner = answers.Owner
			team = answers.Team
			createService = answers.Service
			createTier = answers.Tier
			overlays = answers.Overlays

			// Helm specific questions
			if pType == "helm" || pType == "helmfile" {
				hAnswers := struct {
					RepoName string
					RepoURL  string
					Chart    string
					Version  string
				}{}

				hQs := []*survey.Question{
					{Name: "repoName", Prompt: &survey.Input{Message: "Chart Repo Name:", Default: createChartRepo}},
					{Name: "repoURL", Prompt: &survey.Input{Message: "Chart Repo URL:", Default: createChartRepoURL}},
					{Name: "chart", Prompt: &survey.Input{Message: "Chart Name:", Default: createChartName}},
					{Name: "version", Prompt: &survey.Input{Message: "Chart Version:", Default: createChartVer}},
				}
				if err := survey.Ask(hQs, &hAnswers); err != nil {
					return err
				}

				createChartRepo = hAnswers.RepoName
				createChartRepoURL = hAnswers.RepoURL
				createChartName = hAnswers.Chart
				createChartVer = hAnswers.Version
			}
		} else {
			// Non-interactive overlay logic
			if cmd.Flags().Changed("overlays") {
				parts := strings.Split(createOverlays, ",")
				for _, p := range parts {
					if trim := strings.TrimSpace(p); trim != "" {
						overlays = append(overlays, trim)
					}
				}
			} else if cmd.Flags().Changed("overlay-set") {
				switch createOverlaySet {
				case "all":
					overlays = defaultOverlays
				case "none":
					overlays = []string{}
				default:
					// naive filter: if set contains the string
					for _, o := range defaultOverlays {
						if strings.Contains(o, createOverlaySet) {
							overlays = append(overlays, o)
						}
					}
				}
			} else {
				// Default behavior if neither flag is set: use all from config
				overlays = defaultOverlays
			}
		}

		// Required Validations
		if createName == "" {
			return fmt.Errorf("--name is required")
		}
		if err := validator.ValidateRequired("owner", owner); err != nil {
			return err
		}
		if err := validator.ValidateRequired("team", team); err != nil {
			return err
		}
		if err := validator.ValidateRequired("service", createService); err != nil {
			return err
		}

		// Parse extra labels
		extraLabels := make(map[string]string)
		for _, l := range createExtraLabels {
			parts := strings.SplitN(l, "=", 2)
			if len(parts) == 2 {
				extraLabels[parts[0]] = parts[1]
			}
		}

		// Load configured label keys
		labelKeys := map[string]string{
			"owner":   viper.GetString("labels.owner"),
			"team":    viper.GetString("labels.team"),
			"service": viper.GetString("labels.service"),
			"tier":    viper.GetString("labels.tier"),
		}

		opts := scaffold.Options{
			Name:          createName,
			Root:          root,
			Type:          pType,
			Namespace:     createNamespace,
			Owner:         owner,
			Team:          team,
			Service:       createService,
			Tier:          createTier,
			Overlays:      overlays,
			ChartRepoName: createChartRepo,
			ChartRepoURL:  createChartRepoURL,
			ChartName:     createChartName,
			ChartVersion:  createChartVer,
			ExtraLabels:   extraLabels,
			LabelKeys:     labelKeys,
			Force:         createForce,
			DryRun:        createDryRun,
		}

		s := scaffold.New(AppFs)
		return s.Scaffold(opts)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringVar(&createName, "name", "", "Sub-project name (required)")
	createCmd.Flags().StringVar(&createRoot, "root", "raw/custom/cluster-bootstrap", "Root directory")
	createCmd.Flags().StringVar(&createType, "type", "raw", "Type: helm, raw")
	createCmd.Flags().StringVar(&createNamespace, "namespace", "default", "Target namespace")
	createCmd.Flags().StringVar(&createOwner, "owner", "", "Owner slug")
	createCmd.Flags().StringVar(&createTeam, "team", "", "Team name")
	createCmd.Flags().StringVar(&createService, "service", "", "Service name")
	createCmd.Flags().StringVar(&createTier, "tier", "2", "Tier: 0, 1, 2")

	createCmd.Flags().StringVar(&createChartRepo, "chart-repo", "", "Helm chart repo name")
	createCmd.Flags().StringVar(&createChartRepoURL, "chart-repo-url", "", "Helm chart repo URL")
	createCmd.Flags().StringVar(&createChartName, "chart-name", "", "Helm chart name")
	createCmd.Flags().StringVar(&createChartVer, "chart-version", "", "Helm chart version")

	createCmd.Flags().StringVar(&createOverlays, "overlays", "", "Comma-separated list of overlays")
	createCmd.Flags().StringVar(&createOverlaySet, "overlay-set", "", "Overlay set: cloud, onprem, all, none")

	createCmd.Flags().BoolVar(&createForce, "force", false, "Overwrite existing files")
	createCmd.Flags().BoolVar(&createDryRun, "dry-run", false, "Preview changes")
	createCmd.Flags().StringSliceVar(&createExtraLabels, "labels-extra", []string{}, "Extra labels key=value")
	createCmd.Flags().BoolVarP(&createInteractive, "interactive", "i", false, "Interactive mode")
}
