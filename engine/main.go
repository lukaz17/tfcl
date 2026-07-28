// Copyright (C) 2025 T-Force I/O
// This file is part of TFcl
//
// TFcl is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// TFcl is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with TFcl. If not, see <https://www.gnu.org/licenses/>.

package engine

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/tforce-io/tf-golib/opx"
)

var majorVersion = 0
var minorVersion = 0
var patchVersion = 0
var gitCommit, gitDate, gitBranch string

// Log error message.
func logProgramError(logger zerolog.Logger, err error) {
	if err != nil {
		logger.Err(err).Msg("Unexpected error has occurred. Program will exit.")
	}
}

// Return current version of the application.
func version() string {
	originDate := time.Date(2024, time.August, 13, 0, 0, 0, 0, time.UTC)
	gitDate2, err := time.Parse("20060102", gitDate)
	buildDate := opx.Ternary(err == nil, gitDate2, time.Now().UTC())
	duration := buildDate.Sub(originDate)
	minor := minorVersion
	patch := strconv.Itoa(patchVersion)
	if gitBranch == "master" || gitBranch == "HEAD" {
		// do nothing
	} else if gitBranch == "release" {
		minor += 1
		patch = patch + "-rc"
	} else if strings.Contains(gitBranch, "feat/") {
		minor += 1
		patch = patch + "-dev"
	} else {
		patch = strconv.Itoa(patchVersion+1) + "-dev"
	}
	if gitCommit != "" && len(gitCommit) >= 8 {
		return fmt.Sprintf("%d.%d.%s.%d-%s", majorVersion, minor, patch, duration.Milliseconds()/int64(86400000), gitCommit[:8])
	}
	return fmt.Sprintf("%d.%d.%s.%d", majorVersion, minor, patch, duration.Milliseconds()/int64(86400000))
}

// Initialize configurations, loggings for internal modules, and display basic
// information about this invocation.
func InitApp() *Controller {
	cfg := NewController(true)

	fmt.Printf("\nTFcl v%s\nCopyright (C) 2025 T-Force I/O\n\n", version())
	cfg.Logger.Info().Msg("-----------------")
	cfg.Logger.Info().Msgf("Config directory %s", cfg.Root.ConfigDir)
	cfg.Logger.Info().Msgf("Portable mode %t", cfg.Root.IsPortable)
	cfg.Logger.Info().Msg("-----------------")

	return cfg
}

// Execute the program.
func Execute() {
	rootCmd := &cobra.Command{
		Use:     "tfcl",
		Short:   "Swiss Army Knives on the Command Line.",
		Long:    fmt.Sprintf("TFcl v%s\nCopyright (C) 2025 T-Force I/O", version()),
		Version: version(),
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	rootCmd.AddCommand(LnCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
