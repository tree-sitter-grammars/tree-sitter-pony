package tree_sitter_pony_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_pony "github.com/tree-sitter-grammars/tree-sitter-pony/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_pony.Language())
	if language == nil {
		t.Errorf("Error loading Pony grammar")
	}
}
