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

package builtin_test

import (
	"fmt"

	. "gopkg.in/check.v1"

	"github.com/snapcore/snapd/dirs"
	"github.com/snapcore/snapd/interfaces"
	"github.com/snapcore/snapd/interfaces/apparmor"
	"github.com/snapcore/snapd/interfaces/builtin"
	"github.com/snapcore/snapd/interfaces/udev"
	"github.com/snapcore/snapd/snap"
	"github.com/snapcore/snapd/testutil"
)

type crosEcInterfaceSuite struct {
	iface    interfaces.Interface
	slotInfo *snap.SlotInfo
	slot     *interfaces.ConnectedSlot
	plugInfo *snap.PlugInfo
	plug     *interfaces.ConnectedPlug
}

var _ = Suite(&crosEcInterfaceSuite{
	iface: builtin.MustInterface("cros-ec"),
})

const crosEcConsumerYaml = `name: consumer
version: 0
apps:
 app:
  plugs: [cros-ec]
`

const crosEcCoreYaml = `name: core
version: 0
type: os
slots:
  cros-ec:
`

func (s *crosEcInterfaceSuite) SetUpTest(c *C) {
	s.plug, s.plugInfo = MockConnectedPlug(c, crosEcConsumerYaml, nil, "cros-ec")
	s.slot, s.slotInfo = MockConnectedSlot(c, crosEcCoreYaml, nil, "cros-ec")
}

func (s *crosEcInterfaceSuite) TestName(c *C) {
	c.Assert(s.iface.Name(), Equals, "cros-ec")
}

func (s *crosEcInterfaceSuite) TestSanitizeSlot(c *C) {
	c.Assert(interfaces.BeforePrepareSlot(s.iface, s.slotInfo), IsNil)
}

func (s *crosEcInterfaceSuite) TestSanitizePlug(c *C) {
	c.Assert(interfaces.BeforePreparePlug(s.iface, s.plugInfo), IsNil)
}

func (s *crosEcInterfaceSuite) TestAppArmorSpec(c *C) {
	appSet, err := interfaces.NewSnapAppSet(s.plug.Snap(), nil)
	c.Assert(err, IsNil)
	spec := apparmor.NewSpecification(appSet)
	c.Assert(spec.AddConnectedPlug(s.iface, s.plug, s.slot), IsNil)
	c.Assert(spec.SecurityTags(), DeepEquals, []string{"snap.consumer.app"})
	snippet := spec.SnippetForTag("snap.consumer.app")
	c.Assert(snippet, testutil.Contains, "/dev/cros_ec rw,")
	c.Assert(snippet, testutil.Contains, "/dev/cros_fp rw,")
	c.Assert(snippet, testutil.Contains, "/dev/cros_pd rw,")
	c.Assert(snippet, testutil.Contains, "/dev/cros_tp rw,")
	c.Assert(snippet, testutil.Contains, "/dev/cros_ish rw,")
	c.Assert(snippet, testutil.Contains, "/dev/cros_scp rw,")
	c.Assert(snippet, testutil.Contains, "/sys/devices/platform/**/cros_ec_dev/** r,")
}

func (s *crosEcInterfaceSuite) TestUDevSpec(c *C) {
	appSet, err := interfaces.NewSnapAppSet(s.plug.Snap(), nil)
	c.Assert(err, IsNil)
	udevSpec := udev.NewSpecification(appSet)
	c.Assert(udevSpec.AddConnectedPlug(s.iface, s.plug, s.slot), IsNil)
	c.Assert(udevSpec.Snippets(), HasLen, 7)
	c.Assert(udevSpec.Snippets(), testutil.Contains, `# cros-ec
KERNEL=="cros_ec", TAG+="snap_consumer_app"`)
	c.Assert(udevSpec.Snippets(), testutil.Contains, `# cros-ec
KERNEL=="cros_fp", TAG+="snap_consumer_app"`)
	c.Assert(udevSpec.Snippets(), testutil.Contains, `# cros-ec
KERNEL=="cros_pd", TAG+="snap_consumer_app"`)
	c.Assert(udevSpec.Snippets(), testutil.Contains, `# cros-ec
KERNEL=="cros_tp", TAG+="snap_consumer_app"`)
	c.Assert(udevSpec.Snippets(), testutil.Contains, `# cros-ec
KERNEL=="cros_ish", TAG+="snap_consumer_app"`)
	c.Assert(udevSpec.Snippets(), testutil.Contains, `# cros-ec
KERNEL=="cros_scp", TAG+="snap_consumer_app"`)
	c.Assert(udevSpec.Snippets(), testutil.Contains, fmt.Sprintf(`TAG=="snap_consumer_app", SUBSYSTEM!="module", SUBSYSTEM!="subsystem", RUN+="%v/snap-device-helper $env{ACTION} snap_consumer_app $devpath $major:$minor"`, dirs.DistroLibExecDir))
}

func (s *crosEcInterfaceSuite) TestStaticInfo(c *C) {
	si := interfaces.StaticInfoOf(s.iface)
	c.Assert(si.ImplicitOnCore, Equals, true)
	c.Assert(si.ImplicitOnClassic, Equals, true)
	c.Assert(si.Summary, Equals, `allows access to the ChromeOS Embedded Controller`)
	c.Assert(si.BaseDeclarationSlots, testutil.Contains, "cros-ec")
}

func (s *crosEcInterfaceSuite) TestAutoConnect(c *C) {
	c.Assert(s.iface.AutoConnect(s.plugInfo, s.slotInfo), Equals, true)
}

func (s *crosEcInterfaceSuite) TestInterfaces(c *C) {
	c.Check(builtin.Interfaces(), testutil.DeepContains, s.iface)
}
