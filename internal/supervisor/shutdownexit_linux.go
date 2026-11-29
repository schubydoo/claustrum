package supervisor

// quietEveryShutdownExit is false on Linux: a child that the shutdown sweep sent
// SIGTERM first logs its exited line (87375cc7 and 13047a51, measured on Linux).
const quietEveryShutdownExit = false
