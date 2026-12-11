package core

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestComponentSchemaMetadataValidates(t *testing.T) {
	for _, schema := range ComponentSchemas() {
		t.Run(schema.Type, func(t *testing.T) {
			if schema.Description == "" {
				t.Fatal("component description missing")
			}
			for _, name := range schema.PropertyNames() {
				p := schema.Property(name)
				if p.Type == "" || p.Description == "" {
					t.Errorf("incomplete metadata for %s: %+v", name, p)
				}
				if p.Default != "" {
					var value any
					if err := json.Unmarshal([]byte(p.Default), &value); err != nil {
						t.Fatalf("%s default is not valid JSON: %v", name, err)
					}
					if text, ok := value.(string); ok && len(p.Enum) != 0 && !slices.Contains(p.Enum, text) {
						t.Errorf("%s default not in documented enum", name)
					}
					if err := ValidateProp("fixture", name, value, nil); err != nil {
						t.Errorf("%s default is rejected by runtime: %v", name, err)
					}
				}
				for _, value := range p.Enum {
					if err := ValidateProp("fixture", name, value, nil); err != nil {
						t.Errorf("%s enum value %q is rejected: %v", name, value, err)
					}
				}
				if p.StrictEnum && ValidateProp("fixture", name, "not-a-valid-enum-member", nil) == nil {
					t.Errorf("%s strict enum accepts an unknown value", name)
				}
			}
		})
	}
}
