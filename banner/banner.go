package banner

import (
	"fmt"
)

// prints the version message
const version = "v0.0.1"

func PrintVersion() {
	fmt.Printf("Current urlcut version %s\n", version)
}

// Prints the Colorful banner
func PrintBanner() {
	banner := `                                                                 
                __              __ 
  __  __ _____ / /_____ __  __ / /_
 / / / // ___// // ___// / / // __/
/ /_/ // /   / // /__ / /_/ // /_  
\__,_//_/   /_/ \___/ \__,_/ \__/
`
	fmt.Printf("%s\n%40s\n\n", banner, "Current urlcut version "+version)
}

