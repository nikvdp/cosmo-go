  execve(payload, argv, environ);
  fprintf(stderr, "cosmo: cannot execute %s: %s\n", payload, strerror(errno));
  return errno == ENOENT ? 127 : 126;