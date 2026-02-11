package advanced

import (
	"io"
	"os/exec"
	"strings"
)

func osProcesses() {
	cmd := exec.Command("echo", "Hello World!")
	output, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	println(string(output))

	cmd = exec.Command("grep", "foo")
	cmd.Stdin = strings.NewReader("foo\nbar\nbaz\n")

	output, err = cmd.Output()
	if err != nil {
		panic(err)
	}
	println(string(output))

	cmd = exec.Command("sleep", "5")
	err = cmd.Start()
	if err != nil {
		panic(err)
	}
	err = cmd.Wait()
	if err != nil {
		panic(err)
	}
	println("Sleep command completed")

	// To kill a process
	cmd = exec.Command("sleep", "30")
	err = cmd.Start()
	if err != nil {
		panic(err)
	}
	err = cmd.Process.Kill()
	if err != nil {
		panic(err)
	}
	println("Sleep command killed")

	pr, pw := io.Pipe()

	cmd = exec.Command("grep", "foo")
	cmd.Stdin = pr

	go func() {
		defer pw.Close()
		pw.Write([]byte("food is good\nbar\nbaz\n"))
	}()
	output, err = cmd.Output()
	if err != nil {
		panic(err)
	}
	println(string(output))

	cmd = exec.Command("ls", "-la")
	output, err = cmd.CombinedOutput()
	if err != nil {
		panic(err)
	}
	println(string(output))
}
