package main

import (
	"slices"
	"testing"
)

// A flag after the image would go to the check's command, not to Docker.
func TestDockerArgs_Run_StartsAnInitProcessThatReapsZombies(t *testing.T) {
	box := sandbox{image: "checks:1"}

	args := box.dockerArgs(checkRun{target: "test"})

	init, image := slices.Index(args, "--init"), slices.Index(args, box.image)
	if init < 0 || init > image {
		t.Errorf("--init is not among Docker's options: %v", args)
	}
}
