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
	"os"

	"github.com/rs/zerolog"
	"github.com/tforceaio/tfcl/config"
)

// Controller is the entrypoint for working with application configurations and loggings.
type Controller struct {
	Root   *config.RootConfig
	Logger zerolog.Logger
}

// Entrypoint for creating new instance of Controller.
// useFS will instruct this function to read configurations and create log file.
func NewController(useFS bool) *Controller {
	cfg, err := config.InitKoanf(useFS)
	if err != nil {
		logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().Logger()
		logger.Err(err).Msg("error initializing config")
		return &Controller{
			Root:   cfg,
			Logger: logger,
		}
	}

	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().Logger()
	return &Controller{
		Root:   cfg,
		Logger: logger,
	}
}

// Execute additional clean up when terminate the app.
func (c *Controller) Close() {
}
