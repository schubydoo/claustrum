package supervisor

// quietEveryShutdownExit is false on Linux: a child that the shutdown sweep sent
// SIGTERM first and that exited on it logs its exited line (87375cc7 and 13047a51,
// measured on Linux). One that died by the group SIGKILL logs none (shutdownExitQuiet).
const quietEveryShutdownExit = false
