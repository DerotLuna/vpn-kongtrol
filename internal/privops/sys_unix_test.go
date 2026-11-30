//go:build linux || darwin

package privops

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestRunNamedPreservesMulticallName(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"iptables", "ip6tables"} {
		t.Run(name, func(t *testing.T) {
			out, err := runNamed(context.Background(), exe, name, "-test.run=^TestRunNamedHelper$")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(out, name+"\n") {
				t.Fatalf("argv[0] output = %q", out)
			}
		})
	}
}

func TestRunNamedHelper(t *testing.T) {
	fmt.Println(os.Args[0])
}
