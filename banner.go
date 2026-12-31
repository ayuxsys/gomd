package main

import (
	"fmt"
	"os"
)

func printBanner() {
	fmt.Fprint(os.Stderr, `
                              __
   ____ _____  ____ ___  ____/ /
  / __  / __ \/ __  __ \/ __  /
 / /_/ / /_/ / / / / / / /_/ /
 \__, /\____/_/ /_/ /_/\__,_/
/____/

`)
	fmt.Fprint(os.Stderr, "    "+VersionString()+" with <3 by @ayuxsys\n\n")
}
