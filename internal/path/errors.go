// SPDX-License-Identifier: GPL-2.0-only

package path

import "errors"

var errCapTooSmall = errors.New("path: in-flight cap must be at least 3")
