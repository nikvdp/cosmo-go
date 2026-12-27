// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"cmd/internal/pathcache"
	"cmd/link/internal/loader"
	"fmt"
	"internal/buildcfg"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func cosmoTool(path string) string {
	name, err := pathcache.Tool(path, AtExit)
	if err != nil {
		Exitf("preparing %s: %v", path, err)
	}
	return name
}

// linkEmbeddedCosmo uses the SDK's BFD linker directly. The input is already
// an object file, so we need neither a C compiler nor its feature probes.
// Keep the startup objects, scripts and page sizes in sync with cosmocross.
func (ctxt *Link) linkEmbeddedCosmo(ld string) {
	if ctxt.BuildMode != BuildModeExe || ctxt.linkShared {
		Exitf("embedded Cosmopolitan linker requires a static executable")
	}
	tools := filepath.Dir(ld)
	dir := filepath.Join(tools, buildcfg.GOARCH)
	out := *flagOutfile
	if !*flagApeELF {
		out = filepath.Join(*flagTmpdir, "a.elf")
	}
	args := []string{"-static", "-o", out, "-L" + dir}
	page, script := "16384", "aarch64.lds"
	if ctxt.IsAMD64() {
		page, script = "4096", "ape.lds"
		args = append(args, "-m", "elf_x86_64", dir+"/ape-no-modify-self.o")
	} else {
		args = append(args, "-X", "-EL", "-maarch64linux")
	}
	args = append(args, dir+"/crt.o")
	if debug_s || *FlagW {
		args = append(args, "-S")
	}
	if len(buildinfo) != 0 {
		args = append(args, fmt.Sprintf("--build-id=0x%x", buildinfo))
	} else if *flagHostBuildid == "none" {
		args = append(args, "--build-id=none")
	}
	var exports []string
	ctxt.loader.ForAllCgoExportDynamic(func(s loader.Sym) {
		exports = append(exports, "--export-dynamic-symbol="+ctxt.loader.SymExtname(s))
	})
	sort.Strings(exports)
	args = append(args, exports...)
	if ctxt.compressDWARF {
		args = append(args, "--compress-debug-sections=zlib")
	}
	obj := filepath.Join(*flagTmpdir, "go.o")
	hosts := ctxt.hostobjCopy()
	cleanTimeStamps(hosts)
	cleanTimeStamps([]string{obj})
	args = append(args, obj)
	args = append(args, hosts...)
	for _, flags := range [][]string{ldflag, flagExtldflags} {
		for _, arg := range flags {
			if value, ok := strings.CutPrefix(arg, "-Wl,"); ok {
				args = append(args, strings.Split(value, ",")...)
			} else {
				args = append(args, arg)
			}
		}
	}
	if ctxt.IsAMD64() {
		args = append(args, "-T", writeCosmoLinkerScript())
	}
	args = append(args, "-z", "noexecstack", "-T", dir+"/"+script,
		"-z", "common-page-size="+page, "-z", "max-page-size=16384", dir+"/libcosmo.a")
	for _, cmd := range []*exec.Cmd{exec.Command(cosmoTool(ld), args...), exec.Command(cosmoTool(tools+"/fixupobj"), out)} {
		if ctxt.Debugvlog != 0 {
			ctxt.Logf("host link: %s\n", cmd)
		}
		output, err := cmd.CombinedOutput()
		if err != nil {
			mayberemoveoutfile()
			Exitf("running %s failed: %v\n%s", cmd, err, output)
		}
		if len(output) != 0 {
			ctxt.Logf("%s", output)
		}
	}
	hostlinkfips(ctxt, out, *flagFipso)
	if !*flagApeELF {
		ctxt.finishCosmo(out)
	}
}
