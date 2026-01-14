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
)

var createCmd = &cobra.Command{
	Use:     "create",
	Aliases: []string{"new"},
	Short:   "Scaffold a deployment directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Resolve Precedence for Root
		resolve := func(flagName, cfgKey string, flagVal string) string {
			if cmd.Flags().Changed(flagName) || rootCmd.PersistentFlags().Changed(flagName) {
				return flagVal
			}
			if viper.IsSet(cfgKey) {
				return viper.GetString(cfgKey)
			}
			return flagVal
		}

		root := resolve("root", "defaultRoot", RootDir)

		handlerInfos := scaffold.HandlerInfos()
		if len(handlerInfos) == 0 {
			return fmt.Errorf("no deployment type handlers registered")
		}

		typeOptions := make([]string, len(handlerInfos))
		for i, info := range handlerInfos {
			typeOptions[i] = info.Type
		}

		defaultType, err := scaffold.DefaultHandlerType()
		if err != nil {
			return err
		}
		dType := defaultType

		// Prompt for Name if missing
		if createName == "" {
			prompt := &survey.Input{
				Message: "Deployment Name:",
			}
			if err := survey.AskOne(prompt, &createName, survey.WithValidator(survey.Required)); err != nil {
				return err
			}
		}

		// Prompt for Root if not set flag
		if !cmd.Flags().Changed("root") && !rootCmd.PersistentFlags().Changed("root") {
			prompt := &survey.Input{
				Message: "Root Directory:",
				Default: root,
			}
			if err := survey.AskOne(prompt, &root); err != nil {
				return err
			}
		}

		// Prompt for Type if not set flag
		if !cmd.Flags().Changed("type") {
			prompt := &survey.Select{
				Message: "Deployment Type:",
				Options: typeOptions,
				Default: dType,
			}
			if err := survey.AskOne(prompt, &dType); err != nil {
				return err
			}
		}

		resolvedType, err := scaffold.ResolveHandlerType(dType)
		if err != nil {
			return err
		}
		dType = resolvedType

		// Prompt for Namespace if not set flag
		if !cmd.Flags().Changed("namespace") {
			prompt := &survey.Input{
				Message: "Namespace:",
				Default: createNamespace,
			}
			if err := survey.AskOne(prompt, &createNamespace); err != nil {
				return err
			}
		}

		// Overlays configuration
		var overlays []string
		defaultOverlays := viper.GetStringSlice("overlaySets")
		if len(defaultOverlays) == 0 {
			defaultOverlays = []string{"onprem-1", "onprem-2", "onprem-3", "cloud-1", "cloud-2", "cloud-3"}
		}

		// Prompt for Overlays if not set flag
		if !cmd.Flags().Changed("overlays") && !cmd.Flags().Changed("overlay-set") {
			prompt := &survey.MultiSelect{
				Message: "Overlays:",
				Options: defaultOverlays,
				Default: defaultOverlays,
			}
			if err := survey.AskOne(prompt, &overlays); err != nil {
				return err
			}
		} else {
			// Resolve overlays from flags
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
					for _, o := range defaultOverlays {
						if strings.Contains(o, createOverlaySet) {
							overlays = append(overlays, o)
						}
					}
				}
			} else {
				overlays = defaultOverlays
			}
		}

		handler, err := scaffold.GetHandler(dType)
		if err != nil {
			return err
		}

		// Handler specific prompts (ALWAYS prompt if not passed?)
		// To adhere to "assume interactivity", the handler should handle its own prompting if fields are missing.
		opts := scaffold.Options{
			Name:          createName,
			Root:          root,
			Type:          dType,
			Namespace:     createNamespace,
			Overlays:      overlays,
			ChartRepoName: createChartRepo,
			ChartRepoURL:  createChartRepoURL,
			ChartName:     createChartName,
			ChartVersion:  createChartVer,
			Force:         createForce,
			DryRun:        createDryRun,
		}

		// If handler requires fields not present, it might fail, or we should explicitly call PromptInteractive.
		// Let's assume we call PromptInteractive to let it ask for missing fields.
		// BUT we shouldn't prompt if the user provided them via flags.
		// The PromptInteractive method in scaffold likely checks validity or missing fields?
		// We'll trust the user wants prompts for things they didn't provide.
		if err := handler.PromptInteractive(&opts); err != nil {
			return err
		}

		// Update back
		createChartRepo = opts.ChartRepoName
		createChartRepoURL = opts.ChartRepoURL
		createChartName = opts.ChartName
		createChartVer = opts.ChartVersion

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

			// Interactive prompt if NOT overridden via CLI or explicit flag
			// We track if it was provided? cliLabelValues has it.
			if _, ok := cliLabelValues[l.Name]; !ok {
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

	createCmd.Flags().StringVarP(&createName, "name", "n", "", "Deployment name (required)")
	createCmd.Flags().StringVarP(&createType, "type", "t", "manifests", "Type: manifests, helm, helm-oci")
	createCmd.Flags().StringVarP(&createNamespace, "namespace", "N", "default", "Target namespace")

	createCmd.Flags().StringVar(&createChartRepo, "chart-repo", "", "Helm chart repo name")
	createCmd.Flags().StringVar(&createChartRepoURL, "chart-repo-url", "", "Helm chart repo URL")
	createCmd.Flags().StringVar(&createChartName, "chart-name", "", "Helm chart name")
	createCmd.Flags().StringVar(&createChartVer, "chart-version", "", "Helm chart version")

	createCmd.Flags().StringVarP(&createOverlays, "overlays", "o", "", "Comma-separated list of overlays")
	createCmd.Flags().StringVar(&createOverlaySet, "overlay-set", "", "Overlay set: cloud, onprem, all, none")

	createCmd.Flags().BoolVar(&createForce, "force", false, "Overwrite existing files")
	createCmd.Flags().BoolVar(&createDryRun, "dry-run", false, "Preview changes")
	createCmd.Flags().StringSliceVar(&createExtraLabels, "labels-extra", []string{}, "Extra labels key=value")
}
