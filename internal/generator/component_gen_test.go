package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateComponent(t *testing.T) {
	tDir := t.TempDir()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current working directory: %v", err)
	}

	if err := os.Chdir(tDir); err != nil {
		t.Fatalf("failed to change working directory: %v", err)
	}
	defer os.Chdir(wd)

	tests := []struct {
		name             string
		cfg              ComponentConfig
		expectedFilename string
		mustContain      []string
		expectError      bool
	}{
		{
			name: "AllFilled_WithInterface",
			cfg: ComponentConfig{
				Name:          "something",
				Package:       "srv",
				Type:          "service",
				WithInterface: true,
			},
			expectedFilename: "something_service.go",
			mustContain: []string{
				"package srv",
				"SomethingService interface",
				"somethingService struct",
				"func NewSomethingService() SomethingService",
				"return &somethingService{}",
			},
		},
		{
			name: "AllFilled_NoInterface",
			cfg: ComponentConfig{
				Name:          "something",
				Package:       "srv",
				Type:          "service",
				WithInterface: false,
			},
			expectedFilename: "something_service.go",
			mustContain: []string{
				"package srv",
				"SomethingService struct",
				"func NewSomethingService() *SomethingService",
				"return &SomethingService{}",
			},
		},
		{
			name: "SpacedName",
			cfg: ComponentConfig{
				Name:    "first second third",
				Package: "srv",
				Type:    "service",
			},
			expectedFilename: "firstsecondthird_service.go",
			mustContain: []string{
				"package srv",
				"FirstSecondThirdService struct",
				"func NewFirstSecondThirdService() *FirstSecondThirdService",
			},
		},
		{
			name: "SpacedName_TrailingLeading",
			cfg: ComponentConfig{
				Name:    " second ",
				Package: "srv",
				Type:    "service",
			},
			expectedFilename: "second_service.go",
			mustContain: []string{
				"package srv",
				"SecondService struct",
				"func NewSecondService() *SecondService",
			},
		},
		{
			name: "Error_EmptyName",
			cfg: ComponentConfig{
				Name:    "   ",
				Package: "srv",
				Type:    "service",
			},
			expectError: true,
		},
		{
			name: "Error_InvalidNameCharacter_ContainsSpecial",
			cfg: ComponentConfig{
				Name:    "some&thing",
				Package: "srv",
				Type:    "service",
			},
			expectError: true,
		},
		{
			name: "Error_InvalidNameCharacter_StartsWithOtherThanLetter",
			cfg: ComponentConfig{
				Name:    "_something",
				Package: "srv",
				Type:    "service",
			},
			expectError: true,
		},
		{
			name: "SpacedType",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    "side service",
			},
			expectedFilename: "something_sideservice.go",
			mustContain: []string{
				"package srv",
				"SomethingSideService struct",
				"func NewSomethingSideService() *SomethingSideService",
			},
		},
		{
			name: "SpacedType_TrailingLeading",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    " service ",
			},
			expectedFilename: "something_service.go",
			mustContain: []string{
				"package srv",
				"SomethingService struct",
				"func NewSomethingService() *SomethingService",
			},
		},
		{
			name: "Error_EmptyType",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    "   ",
			},
			expectError: true,
		},
		{
			name: "Error_InvalidTypeCharacter_ContainsSpecial",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    "serv&ice",
			},
			expectError: true,
		},
		{
			name: "Error_InvalidTypeCharacter_StartsWithOtherThanLetter",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    "_service",
			},
			expectError: true,
		},
		{
			name: "Valid_PackageWithUnderscore",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "serv_ice_",
				Type:    "service",
			},
			expectedFilename: "something_service.go",
			mustContain: []string{
				"package serv_ice_",
				"SomethingService struct",
			},
		},
		{
			name: "Valid_EmptyPackageProvidedType",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "   ",
				Type:    "service",
			},
			expectedFilename: "something_service.go",
			mustContain: []string{
				"package service",
				"SomethingService struct",
			},
		},
		{
			name: "Error_InvalidPackage_ContainsSpecial",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "side srv",
				Type:    "service",
			},
			expectError: true,
		},
		{
			name: "Valid_PackageContainsUppercase",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "sideSrv",
				Type:    "service",
			},
			expectedFilename: "something_service.go",
			mustContain: []string{
				"package sidesrv",
			},
		},
		{
			name: "Error_InvalidPackage_GoReservedKeyword",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "interface",
				Type:    "service",
			},
			expectError: true,
		},
		{
			name: "Valid_SubdirectorySingleLevel",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    "service",
				Dir:     "services",
			},
			expectedFilename: "services/something_service.go",
			mustContain: []string{
				"package srv",
				"SomethingService struct",
				"func NewSomethingService() *SomethingService",
			},
		},
		{
			name: "Valid_SubdirectoryNested",
			cfg: ComponentConfig{
				Name:    "something",
				Package: "srv",
				Type:    "service",
				Dir:     "internal/app/service",
			},
			expectedFilename: "internal/app/service/something_service.go",
			mustContain: []string{
				"package srv",
				"SomethingService struct",
				"func NewSomethingService() *SomethingService",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := GenerateComponent(test.cfg)

			if test.expectError {
				if err == nil {
					t.Errorf("expected an error for case %s, got nil", test.name)
				}
				return
			}

			if err != nil {
				t.Fatalf("GenerateComponent returned an error: %v", err)
			}

			if _, err := os.Stat(test.expectedFilename); os.IsNotExist(err) {
				t.Errorf("expected file '%s' to exist, was not found", test.expectedFilename)
			}

			content, err := os.ReadFile(test.expectedFilename)
			if err != nil {
				t.Fatalf("failed to read generated file '%s': %v", test.expectedFilename, err)
			}

			contentStr := string(content)

			for _, text := range test.mustContain {
				if !strings.Contains(contentStr, text) {
					t.Errorf("generated file missing expected content: %s", text)
				}
			}

			defer func() {
				_ = os.Remove(test.expectedFilename)

				if test.cfg.Dir != "" {
					dirParts := strings.Split(filepath.ToSlash(strings.TrimSpace(test.cfg.Dir)), "/")
					if len(dirParts) > 0 && dirParts[0] != "." && dirParts[0] != "" {
						_ = os.RemoveAll(dirParts[0])
					}
				}
			}()
		})
	}
}
