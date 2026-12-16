package configmodel

import (
	"reflect"
	"testing"
)

func TestDiffReportsPathsWithoutValues(t *testing.T) {
	before := sampleModel()
	after := sampleModel()
	after.Outbounds[0].Password = "super-secret"
	after.MixedPort = 7891
	paths, err := Diff(before, after)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/mixed_port", "/outbounds"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("unexpected diff paths: %#v", paths)
	}
}

func TestRedactedDoesNotMutateOriginal(t *testing.T) {
	model := sampleModel()
	model.Outbounds[0].Password = "private"
	model.Outbounds[0].UUID = "private-uuid"
	redacted := model.Redacted()
	if redacted.Outbounds[0].Password != "[REDACTED]" || redacted.Outbounds[0].UUID != "[REDACTED]" {
		t.Fatalf("credentials were not redacted: %+v", redacted.Outbounds[0])
	}
	if model.Outbounds[0].Password != "private" || model.Outbounds[0].UUID != "private-uuid" {
		t.Fatal("redaction mutated the source model")
	}
}
