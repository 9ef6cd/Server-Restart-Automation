package main

import (
	"errors"
	"os/exec"
)

func killScreen() error {
	// this should be obvious if you some how forget and cant read what its doing this kills all screen instances
	cmd := exec.Command("bash", "-c", `screen -ls | awk '/\t/{print $1}' | xargs -r screen -S {} -X quit`)
	err := cmd.Run()
	if err != nil {
		return errors.New("screenkill is somehow fucked pls fix" + err.Error())
	}
	return nil
}

