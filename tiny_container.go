package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "child" {
		// child process
		fmt.Println("=> [container] initializing...")

		if err := syscall.Sethostname([]byte("tiny-container")); err != nil {
			panic(err)
		}

		if err := syscall.Chroot("./rootfs"); err != nil {
			panir(err)
		}
		if err := os.Chdir("/"); err != nil {
			panic(err)
		}

		if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
			panic(err)
		}

		cmd := exec.Command("/bin/bash")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			panic(err)
		}

		syscall.Unmount("/proc", 0)
	} else {
		// father process
		fmt.Println("=> [host] creating container process...")

		cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[1:]...)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Sderr = os.Stderr
		
		// Linux kernel provides namespaces to isolate resources
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Cloneflags: syscall.CLONE_NEWUTS | // UNIX Time-sharing System
				syscall.CLONE_NEWPID |         // Process ID
				syscall.CLONE_NEWNS,           // Mount namespace
		}

		if err := cmd.Run(); err != nil {
			panic(err)
		}
	}
}