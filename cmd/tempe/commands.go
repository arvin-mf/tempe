package main

import (
	"github.com/arvin-mf/tempe/internal/generator"
	"github.com/spf13/cobra"
)

func init() {
	cmds := []*cobra.Command{
		serviceCmd,
		boilCmd,
	}

	for _, cmd := range cmds {
		setupFlags(cmd)
		rootCmd.AddCommand(cmd)
	}
}

func setupFlags(c *cobra.Command) {
	c.Flags().StringP("name", "n", "", "Name of the component (required)")
	c.Flags().StringP("pkg", "p", "", "Package name (default: component type)")
	c.Flags().StringP("dir", "d", "", "Target directory name (default: .)")
	c.Flags().BoolP("interface", "i", false, "Generate the component with an interface along")
	c.MarkFlagRequired("name")
}

var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Generate a new service file",
	Run: func(cmd *cobra.Command, args []string) {
		runGenerator(cmd, "service")
	},
}

var boilCmd = &cobra.Command{
	Use:   "boil <type>",
	Short: "Boil (generate) a custom component boilerplate",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runGenerator(cmd, args[0])
	},
}

func runGenerator(c *cobra.Command, compType string) {
	name, _ := c.Flags().GetString("name")
	pkg, _ := c.Flags().GetString("pkg")
	dir, _ := c.Flags().GetString("dir")
	withInterface, _ := c.Flags().GetBool("interface")

	cfg := generator.ComponentConfig{
		Name:          name,
		Package:       pkg,
		Type:          compType,
		Dir:           dir,
		WithInterface: withInterface,
	}

	cleanPkg, err := generator.GenerateComponent(cfg)
	if err != nil {
		c.Printf("Failed to generate %s: %v\n", compType, err)
		return
	}

	c.Printf("Successfully generated %s in package %s!\n", name, cleanPkg)
}
