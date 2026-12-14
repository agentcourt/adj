package cliio

import (
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"
)

func TestParseReturnsHelpOutputFailure(t *testing.T) {
	output := NewErrorWriter(errorWriter{})
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(output)
	help, err := Parse(fs, []string{"-h"}, output)
	if !help || err == nil || !strings.Contains(err.Error(), "write command output") {
		t.Fatalf("help = %t, error = %v", help, err)
	}
}

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestSplitExample(t *testing.T) {
	newFlags := func() *flag.FlagSet {
		fs := flag.NewFlagSet("run", flag.ContinueOnError)
		fs.String("pi-image", "", "")
		fs.Bool("verbose", false, "")
		return fs
	}
	tests := []struct {
		name    string
		args    []string
		flags   []string
		example string
	}{
		{name: "options after example", args: []string{"ex01", "--pi-image", "img", "--verbose"}, flags: []string{"--pi-image", "img", "--verbose"}, example: "ex01"},
		{name: "options before example", args: []string{"--pi-image=img", "--verbose", "ex01"}, flags: []string{"--pi-image=img", "--verbose"}, example: "ex01"},
		{name: "example after separator", args: []string{"--verbose", "--", "-odd"}, flags: []string{"--verbose"}, example: "-odd"},
		{name: "no example", args: []string{"--pi-image", "img"}, flags: []string{"--pi-image", "img"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			flags, example, err := SplitExample(newFlags(), test.args)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(flags, test.flags) || example != test.example {
				t.Fatalf("SplitExample(%q) = %q, %q", test.args, flags, example)
			}
		})
	}
	if _, _, err := SplitExample(newFlags(), []string{"ex01", "ex02"}); err == nil || err.Error() != "run accepts at most one example name" {
		t.Fatalf("two examples error = %v", err)
	}
}
