#include <cosmo.h>
#include <errno.h>
#include <libc/nt/pedef.internal.h>
#include <libc/nt/runtime.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

extern char **environ;

static const char *host_os(void) {
  if (__hostos & _HOSTLINUX) return "linux";
  if (__hostos & _HOSTXNU) return "darwin";
  if (__hostos & _HOSTWINDOWS) return "windows";
  if (__hostos & _HOSTFREEBSD) return "freebsd";
  if (__hostos & _HOSTOPENBSD) return "openbsd";
  if (__hostos & _HOSTNETBSD) return "netbsd";
  return 0;
}

static const char *host_arch(void) {
  uint16_t process_machine;
  uint16_t native_machine;

  if (IsAarch64()) return "arm64";
  if (IsWindows()) {
    process_machine = 0;
    native_machine = 0;
    if (IsWow64Process2(GetCurrentProcess(), &process_machine, &native_machine) &&
        native_machine == kNtImageFileMachineArm64) {
      return "arm64";
    }
  }
  return "amd64";
}

int main(int argc, char **argv) {
  const char *os = host_os();
  const char *arch = host_arch();
  char payload[64];

  (void)argc;
  if (!os) {
    fputs("cosmo: unsupported host operating system\n", stderr);
    return 126;
  }
  if (snprintf(payload, sizeof(payload), "/zip/%s-%s", os, arch) >=
      (int)sizeof(payload)) {
    fputs("cosmo: payload path is too long\n", stderr);
    return 126;
  }
  execve(payload, argv, environ);
  fprintf(stderr, "cosmo: cannot execute %s: %s\n", payload, strerror(errno));
  return errno == ENOENT ? 127 : 126;
}
