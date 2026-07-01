package main

import (
	"fmt"

	"github.com/arvin-mf/tempe/internal/generator"
	"github.com/spf13/cobra"
)

func init() {
	setupFlags(serviceCmd)
	rootCmd.AddCommand(serviceCmd)
}

func setupFlags(c *cobra.Command) {
	c.Flags().StringP("name", "n", "", "Name of the component (required)")
	c.Flags().StringP("pkg", "p", "", "Package name (default: component type)")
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

func runGenerator(c *cobra.Command, compType string) {
	name, _ := c.Flags().GetString("name")
	pkg, _ := c.Flags().GetString("pkg")
	withInterface, _ := c.Flags().GetBool("interface")

	if pkg == "" {
		pkg = compType
	}

	cfg := generator.ComponentConfig{
		Name:          name,
		Package:       pkg,
		Type:          compType,
		WithInterface: withInterface,
	}

	if err := generator.GenerateComponent(cfg); err != nil {
		fmt.Printf("Failed to generate %s: %v\n", compType, err)
		return
	}

	fmt.Printf("Successfully generated %s in package %s!\n", name, pkg)
}
