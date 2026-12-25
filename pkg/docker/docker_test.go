package docker

import (
	"testing"
	"time"
)

func TestDockerClient_InitClient(t *testing.T) {
	dockerClient := &DockerClient{}
	defer dockerClient.Close()

	// 初始化docker client
	err := dockerClient.InitClient()
	if err != nil {
		t.Fatalf("Failed to init docker client: %v", err)
	}
	t.Logf("Docker client initialized successfully")

	// 拉取镜像
	err = dockerClient.PullImage(60*time.Second, "golang:1.23-bookworm", false)
	if err != nil {
		t.Fatalf("Failed to pull image: %v", err)
	}
	t.Logf("Image pulled successfully: %s", "golang:1.23-bookworm")

	// 列出镜像
	images, err := dockerClient.ListImages(10 * time.Second)
	if err != nil {
		t.Fatalf("Failed to list images: %v", err)
	}
	for _, image := range images {
		t.Logf("--------------------------------")
		t.Logf("Repo tags: %v", image.RepoTags)
	}

	// 判断容器是否存在
	exists, err := dockerClient.ContainerExists("golang-test", 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to check container exists: %v", err)
	}
	t.Logf("Container exists: %v", exists)

	// 运行容器
	con_id, err := dockerClient.RunContainer("golang:1.23-bookworm", "golang-container", 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to run container: %v", err)
	}
	t.Logf("Container run successfully: %s", con_id)

	// 获取容器名称
	con_name, err := dockerClient.GetContainerName(con_id, 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to get container name: %v", err)
	}
	t.Logf("Container name: %s", con_name)

	// 通过容器名获得容器 id
	con_id, err = dockerClient.GetContainerId(con_name, 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to get container id: %v", err)
	}
	t.Logf("Container id: %s", con_id)

	// 执行命令
	// 正常命令
	stdout, exit_code, stderr, err := dockerClient.ExecCommand(con_id, []string{"echo", "hello"}, "/", 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to exec command: %v", err)
	}
	t.Logf("Command executed successfully, stdout: %s", stdout)
	t.Logf("Command executed successfully, exit code: %d", exit_code)
	t.Logf("Command executed successfully, stderr: %s", stderr)

	// 错误命令
	stdout, exit_code, stderr, err = dockerClient.ExecCommand(con_id, []string{"go", "--version"}, "/", 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to exec command: %v", err)
	}
	t.Logf("Command executed successfully, stdout: %s", stdout)
	t.Logf("Command executed successfully, exit code: %d", exit_code)
	t.Logf("Command executed successfully, stderr: %s", stderr)

	// 停止容器
	err = dockerClient.StopContainer(con_id, 60*time.Second)
	if err != nil {
		t.Fatalf("Failed to stop container: %v", err)
	}
	t.Logf("Container stopped successfully: %s", con_id)

	// 删除容器
	err = dockerClient.RemoveContainer(con_id, 60*time.Second)
	if err != nil {
		t.Fatalf("Failed to remove container: %v", err)
	}
	t.Logf("Container removed successfully: %s", con_id)
}
