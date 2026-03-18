package cgroups

import (
	"fmt"
	"os"
	"path"
)

func getCgroupPath() (string, error) {
	_, err := os.Stat(path.Join(cgroupsRoot, gockerCgroupPath))
	if err == nil || os.IsNotExist(err) {
		if os.IsNotExist(err) {
			if err := os.Mkdir(path.Join(cgroupsRoot, gockerCgroupPath), 0755); err == nil {
			} else {
				return "", fmt.Errorf("error create cgroup %v", err)
			}
		}
		return path.Join(cgroupsRoot, gockerCgroupPath), nil
	}
	return "", fmt.Errorf("cgroup path error %v", err)
}
