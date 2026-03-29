// -*- Mode: Go; indent-tabs-mode: t -*-

/*
 * Copyright (C) 2026 Framework Computer Inc
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License version 3 as
 * published by the Free Software Foundation.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 *
 */

package builtin

const crosEcSummary = `allows access to the ChromeOS Embedded Controller`

const crosEcBaseDeclarationSlots = `
  cros-ec:
    allow-installation:
      slot-snap-type:
        - core
    deny-auto-connection: true
`

const crosEcConnectedPlugAppArmor = `
# Description: Allow access to the ChromeOS Embedded Controller character
# devices. The cros_ec kernel driver (drivers/platform/chrome/cros_ec_chardev.c)
# creates misc devices for EC communication used by tools like framework_tool,
# ectool, and other hardware management utilities on ChromeOS and Framework
# Computer systems.
#
# The driver creates /dev/cros_ec (main EC), /dev/cros_fp (fingerprint),
# /dev/cros_pd (USB PD), /dev/cros_tp (touchpad EC), /dev/cros_ish (ISH),
# and /dev/cros_scp (SCP). Communication uses ioctl with magic 0xEC.

/dev/cros_ec rw,
/dev/cros_fp rw,
/dev/cros_pd rw,
/dev/cros_tp rw,
/dev/cros_ish rw,
/dev/cros_scp rw,

# Read EC sysfs attributes (version, flash info, USB PD mux info)
/sys/devices/platform/**/cros_ec_dev/** r,
/sys/class/chromeos/**/cros_ec/** r,
`

var crosEcConnectedPlugUDev = []string{
	`KERNEL=="cros_ec"`,
	`KERNEL=="cros_fp"`,
	`KERNEL=="cros_pd"`,
	`KERNEL=="cros_tp"`,
	`KERNEL=="cros_ish"`,
	`KERNEL=="cros_scp"`,
}

func init() {
	registerIface(&commonInterface{
		name:                  "cros-ec",
		summary:               crosEcSummary,
		implicitOnCore:        true,
		implicitOnClassic:     true,
		baseDeclarationSlots:  crosEcBaseDeclarationSlots,
		connectedPlugAppArmor: crosEcConnectedPlugAppArmor,
		connectedPlugUDev:     crosEcConnectedPlugUDev,
	})
}
