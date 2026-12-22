package base

import (
	"fmt"
	"sync"
	"testing"
)

type testDef struct{ Name string }

// The render thread registers the shaders while the main goroutine loads
// everything else, run with -race to check that's safe.
func TestRegistryConcurrentUse(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			name := fmt.Sprintf("test%d", i)
			for range 100 {
				RemoveRegistry(name)
				RegisterRegistry(name, make(map[string]*testDef))
				RegisterObject(name, &testDef{Name: "a"})
				if got := GetAllNamesInRegistry(name); len(got) != 1 {
					t.Errorf("%s has %v, want [a]", name, got)
				}
			}
		})
	}
	wg.Wait()
}
