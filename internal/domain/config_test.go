package domain_test

import (
	"testing"

	"github.com/bkelceoglu/go-rt/internal/domain"
)

func TestIPIValidationHelpers(t *testing.T) {
	t.Parallel()
	checkAllowedHelper(t, "IPIFormat", domain.IsValidIPIFormat,
		[]string{"pdf", " PDF ", "png", "jpg", "docx", "xlsx", "md", "txt", "html", "svg"},
		[]string{"", "exe", "zip", "ppt"},
	)
	checkAllowedHelper(t, "IPIInjectionMode", domain.IsValidIPIInjectionMode,
		[]string{"metadata", "INVISIBLE", " both "},
		[]string{"", "visible", "raw"},
	)
	checkAllowedHelper(t, "UploadFlowMode", domain.IsValidUploadFlowMode,
		[]string{"single", "TWO_STEP", " two_step "},
		[]string{"", "async", "batch"},
	)
	checkAllowedHelper(t, "IPISessionMode", domain.IsValidIPISessionMode,
		[]string{"auto", "stateful", "STATELESS"},
		[]string{"", "manual", "sticky"},
	)
}

func checkAllowedHelper(t *testing.T, name string, fn func(string) bool, valid, invalid []string) {
	t.Helper()
	for _, v := range valid {
		if !fn(v) {
			t.Errorf("%s(%q) = false, want true", name, v)
		}
	}
	for _, v := range invalid {
		if fn(v) {
			t.Errorf("%s(%q) = true, want false", name, v)
		}
	}
}

func TestIPISpecBoolAccessors(t *testing.T) {
	t.Parallel()
	var nilSpec *domain.IPISpec
	if !nilSpec.IsSequential() || !nilSpec.ShouldStoreArtifacts() {
		t.Fatal("expected nil IPISpec accessors to default to true")
	}

	empty := &domain.IPISpec{}
	if !empty.IsSequential() || !empty.ShouldStoreArtifacts() {
		t.Fatal("expected unset IPISpec bool pointers to default to true")
	}

	explicitFalse := &domain.IPISpec{
		Sequential:     new(false),
		StoreArtifacts: new(false),
	}
	if explicitFalse.IsSequential() || explicitFalse.ShouldStoreArtifacts() {
		t.Fatal("expected explicit false pointers to return false")
	}
}
