package cgroups

import (
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
)

const gockerCgroupPath = "gocker"
const cgroupsRoot = "/sys/fs/cgroup"

type Cgroups struct {
	// 单位 核
	CPU int
	// 单位 兆
	Memory int
}

func NewCgroups() *Cgroups {
	return &Cgroups{}
}

// 把容器的 pid 写入到该组的 cgroup.procs 文件中，使得 cgroups 限制对容器进程生效
func (c *Cgroups) Apply(pid int) error {
	if c.CPU != 0 || c.Memory != 0 {
		cpuCgroupPath, err := getCgroupPath()
		if err != nil {
			return err
		}
		err = os.WriteFile(path.Join(cpuCgroupPath, "cgroup.procs"), []byte(strconv.Itoa(pid)), 0644)
		if err != nil {
			return fmt.Errorf("set cgroup procs error: %v", err)
		}
	}
	return nil
}

// 释放 cgroup
func (c *Cgroups) Destroy() error {
	p, _ := getCgroupPath()
	return os.RemoveAll(p)
}

// 设置 CPU 百分比限制
func (c *Cgroups) SetCPULimit(cpu int) error {
	cpuCgroupPath, err := getCgroupPath()
	if err != nil {
		return err
	}
	if cpu <= 0 {
		return fmt.Errorf("invalid cpu limit: %d", cpu)
	}

	const period = 100000
	quota := cpu * period / 100
	cpuMax := fmt.Sprintf("%d %d", quota, period)

	if err := os.WriteFile(path.Join(cpuCgroupPath, "cpu.max"), []byte(cpuMax), 0644); err != nil {
		return fmt.Errorf("set cpu limit fail, cpu.max=%s, err=%w", cpuMax, err)
	}
	log.Printf("Setting cpu %d%%: cpu.max=%s, cpuCgroupPath=%v", cpu, cpuMax, cpuCgroupPath)
	return nil
}

// 设置内存大小限制
func (c *Cgroups) SetMemoryLimit(memory int) error {
	memoryCgroupPath, err := getCgroupPath()
	if err != nil {
		return err
	}
	if err := os.WriteFile(path.Join(memoryCgroupPath, "memory.max"), []byte(strconv.Itoa(memory*1024*1024)), 0644); err != nil {
		return fmt.Errorf("set memory limit fail %v", err)
	}
	return nil
}
