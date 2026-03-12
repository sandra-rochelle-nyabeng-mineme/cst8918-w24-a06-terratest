package main

import (
    "os"
    "os/exec"
    "syscall"
)

func main() {
    azCmd := `C:\Program Files\Microsoft SDKs\Azure\CLI2\wbin\az.cmd`
    cmd := exec.Command(azCmd, os.Args[1:]...)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Stdin = os.Stdin
    cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
    cmd.Run()
    os.Exit(cmd.ProcessState.ExitCode())
}