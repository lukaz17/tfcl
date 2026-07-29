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

package config

import (
	"os"

	"github.com/rs/zerolog"
)

// Return a new ZeroLogger instance.
func InitLogger() zerolog.Logger {
	writer := zerolog.ConsoleWriter{
		NoColor:          true,
		FormatFieldName:  func(i interface{}) string { return "" },
		FormatFieldValue: func(i interface{}) string { return "" },
		FormatLevel:      func(i interface{}) string { return "" },
		FormatTimestamp:  func(i interface{}) string { return "" },
		Out:              os.Stdout,
		PartsOrder:       []string{zerolog.MessageFieldName},
	}
	return zerolog.New(writer)
}
