#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>

static char ordinary_path[] = "/tmp/cosmo-zipos-XXXXXX";

static void check(int condition, const char *operation) {
  if (!condition) {
    fprintf(stderr, "FAIL %s errno=%d\n", operation, errno);
    abort();
  }
}

static void *worker(void *unused) {
  (void)unused;
  for (int iteration = 0; iteration < 2000; ++iteration) {
    int ordinary = open(ordinary_path, O_RDONLY | O_CLOEXEC);
    check(ordinary != -1, "open ordinary file");
    int fd = open("/zip/data", O_RDONLY | O_CLOEXEC);
    check(fd != -1, "open directory");
    check(close(ordinary) == 0, "close ordinary file");
    int copy = fcntl(fd, F_DUPFD_CLOEXEC, 0);
    check(copy != -1, "F_DUPFD_CLOEXEC");
    DIR *dir = fdopendir(copy);
    check(dir != NULL, "fdopendir");
    struct dirent entry, *result;
    do {
      check(readdir_r(dir, &entry, &result) == 0, "readdir_r");
    } while (result);
    check(closedir(dir) == 0, "closedir");
    check(close(fd) == 0, "close directory");
    fd = open("/zip/data/a", O_RDONLY | O_CLOEXEC);
    check(fd != -1, "open file");
    char data[2];
    check(read(fd, data, sizeof(data)) == 2 && data[0] == 'a' && data[1] == '\n', "read file");
    check(close(fd) == 0, "close file");
  }
  return NULL;
}

int main(int argc, char **argv) {
  int count = argc > 1 ? atoi(argv[1]) : 8;
  if (count < 1 || count > 64) return 2;
  int ordinary = mkstemp(ordinary_path);
  check(ordinary != -1, "create ordinary file");
  check(close(ordinary) == 0, "close initial ordinary file");
  pthread_t threads[64];
  for (int i = 0; i < count; ++i)
    check(pthread_create(&threads[i], NULL, worker, NULL) == 0, "pthread_create");
  for (int i = 0; i < count; ++i)
    check(pthread_join(threads[i], NULL) == 0, "pthread_join");
  check(unlink(ordinary_path) == 0, "unlink ordinary file");
  printf("C ZIP DIR PASS %d\n", count);
  return 0;
}
