package supervisor

// quietEveryShutdownExit is false on Linux: a child that the shutdown sweep sent
// SIGTERM first and that exited or died on it logs its exited line (87375cc7 and
// 13047a51, measured on Linux). One that died by the group SIGKILL logs none in most
// runs of both, a race. claustrum logs none for it in every run (shutdownExitQuiet).
const quietEveryShutdownExit = false
