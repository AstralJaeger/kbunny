package cmd

import (
	"fmt"
	"strings"

	"kbunny/pkg/config"
	"kbunny/pkg/scaffold"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	createName         string
	createRoot         string
	createType         string
	createNamespace    string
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

		handlerInfos := scaffold.HandlerInfos()
		if len(handlerInfos) == 0 {
			return fmt.Errorf("no project type handlers registered")
		}

		typeOptions := make([]string, len(handlerInfos))
		for i, info := range handlerInfos {
			typeOptions[i] = info.Type
		}

		defaultType, err := scaffold.DefaultHandlerType()
		if err != nil {
			return err
		}
		pType := defaultType

		setType := func(value string) error {
			resolved, err := scaffold.ResolveHandlerType(value)
			if err != nil {
				return err
			}
			if resolved != "" {
				pType = resolved
			}
			return nil
		}

		if cmd.Flags().Changed("type") {
			if err := setType(createType); err != nil {
				return err
			}
		} else if viper.IsSet("type") {
			if err := setType(viper.GetString("type")); err != nil {
				return err
			}
		} else if createType != "" {
			if err := setType(createType); err != nil {
				return err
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

		var handler scaffold.Handler
		handlerPrompted := false

		// Interactive Prompting
		if createInteractive {
			// Step 0: Resolve defaults correctly
			if root == "" {
				root = "manifests"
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
			answers := struct {
				Root      string
				Type      string
				Namespace string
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
						Options: typeOptions,
						Default: pType,
					},
				},
				{
					Name:   "namespace",
					Prompt: &survey.Input{Message: "Namespace:", Default: createNamespace},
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
			overlays = append([]string(nil), answers.Overlays...)

			resolvedType, err := scaffold.ResolveHandlerType(pType)
			if err != nil {
				return err
			}
			pType = resolvedType

			handler, err = scaffold.GetHandler(pType)
			if err != nil {
				return err
			}

			tmpOpts := scaffold.Options{
				Name:          createName,
				Root:          root,
				Type:          pType,
				Namespace:     createNamespace,
				Overlays:      overlays,
				ChartRepoName: createChartRepo,
				ChartRepoURL:  createChartRepoURL,
				ChartName:     createChartName,
				ChartVersion:  createChartVer,
			}

			if err := handler.PromptInteractive(&tmpOpts); err != nil {
				return err
			}

			handlerPrompted = true
			createChartRepo = tmpOpts.ChartRepoName
			createChartRepoURL = tmpOpts.ChartRepoURL
			createChartName = tmpOpts.ChartName
			createChartVer = tmpOpts.ChartVersion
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

		if handler == nil {
			var err error
			handler, err = scaffold.GetHandler(pType)
			if err != nil {
				return err
			}
		}

		// Required Validations
		if createName == "" {
			return fmt.Errorf("--name is required")
		}

		opts := scaffold.Options{
			Name:          createName,
			Root:          root,
			Type:          pType,
			Namespace:     createNamespace,
			Overlays:      overlays,
			ChartRepoName: createChartRepo,
			ChartRepoURL:  createChartRepoURL,
			ChartName:     createChartName,
			ChartVersion:  createChartVer,
			Force:         createForce,
			DryRun:        createDryRun,
		}

		if createInteractive && !handlerPrompted {
			if err := handler.PromptInteractive(&opts); err != nil {
				return err
			}
			createChartRepo = opts.ChartRepoName
			createChartRepoURL = opts.ChartRepoURL
			createChartName = opts.ChartName
			createChartVer = opts.ChartVersion
		}

		// Parse extra labels
		cliLabelValues := make(map[string]string)
		for _, l := range createExtraLabels {
			parts := strings.SplitN(l, "=", 2)
			if len(parts) == 2 {
				cliLabelValues[parts[0]] = parts[1]
			}
		}

		// Load configured label keys
		var labels []config.LabelDefinition
		if err := viper.UnmarshalKey("labels", &labels); err != nil {
			return fmt.Errorf("failed to load labels config: %w", err)
		}

		labelValues := make(map[string]string)
		configuredLabelNames := make(map[string]bool)

		for _, l := range labels {
			configuredLabelNames[l.Name] = true
			val := l.DefaultValue

			// Dynamic default for service
			if l.Name == "service" && val == "" {
				val = createName
			}

			// CLI override
			if v, ok := cliLabelValues[l.Name]; ok {
				val = v
			}

			// Interactive prompt
			if createInteractive {
				p := &survey.Input{Message: fmt.Sprintf("Label %s:", l.Name), Default: val}
				if err := survey.AskOne(p, &val); err != nil {
					return err
				}
			}
			labelValues[l.Name] = val
		}

		// Add extra labels from CLI that are not in config
		extraLabels := make(map[string]string)
		for k, v := range cliLabelValues {
			if !configuredLabelNames[k] {
				extraLabels[k] = v
			}
		}

		opts.ExtraLabels = extraLabels
		opts.Labels = labels
		opts.LabelValues = labelValues

		s := scaffold.New(AppFs)
		return s.Scaffold(opts)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringVar(&createName, "name", "", "Sub-project name (required)")
	createCmd.Flags().StringVar(&createRoot, "root", "raw/custom/cluster-bootstrap", "Root directory")
	createCmd.Flags().StringVar(&createType, "type", "manifests", "Type: manifests, helm, helm-oci")
	createCmd.Flags().StringVar(&createNamespace, "namespace", "default", "Target namespace")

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
