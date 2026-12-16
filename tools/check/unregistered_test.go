package main

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestNewUnregisteredNames(t *testing.T) {
	base := fstest.MapFS{
		"internal/provider/old.go":      {Data: []byte("package provider\nfunc NewOldResource() resource.Resource { return nil }\n")},
		"internal/provider/provider.go": {Data: []byte("package provider\n")},
	}
	current := fstest.MapFS{
		"internal/provider/old.go":      base["internal/provider/old.go"],
		"internal/provider/new.go":      {Data: []byte("package provider\nfunc NewNewResource() resource.Resource { return nil }\nfunc NewWiredDataSource() datasource.DataSource { return nil }\n")},
		"internal/provider/provider.go": {Data: []byte("package provider\nvar registered = NewWiredDataSource\n")},
	}
	got, err := newUnregisteredNames(base, current)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"NewNewResource"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("new unregistered = %v, want %v", got, want)
	}
}
