package docker

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type ImageSummary struct {
	ID         string   `json:"id"`          // 镜像ID
	SharedSize int64    `json:"shared_size"` // 容器各个层总大小
	RepoTags   []string `json:"repo_tags"`   // 镜像标签
}

type DockerClient struct {
	cli *client.Client
}

// InitClient 初始化 docker 客户端
// @return error 如果初始化失败，返回错误
func (d *DockerClient) InitClient() error {
	// 给 docker 日志提供程序名称，便于排查问题
	// FromEnv 可以从 DOCKER_HOST 读取docker主机地址，默认是 unix:///var/run/docker.sock
	cli, err := client.New(client.FromEnv, client.WithUserAgent("go-infra/1.0.0"))
	if err != nil {
		log.Fatalf("Failed to create docker client: %v", err)
	}
	d.cli = cli
	return err
}

// PullImage 拉取镜像（会自动判断是否存在，不存在则拉取）
// @param timeout 操作超时时间
// @param image 镜像名称
// @param log 是否打印日志
// @return error 如果拉取失败，返回错误
func (d *DockerClient) PullImage(timeout time.Duration, image string, log_pull bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 通过 docker inspect 查看是否已经存在镜像
	var raw_buf bytes.Buffer
	_, err := d.cli.ImageInspect(ctx, image, client.ImageInspectWithRawResponse(&raw_buf))
	if err == nil {
		log.Printf("Image %s already exists\n", image)
		return nil
	}

	out, err := d.cli.ImagePull(ctx, image, client.ImagePullOptions{})
	if err != nil {
		return err
	}
	defer out.Close()

	// 这个流，哪怕不读取，也要进行，这是下载的过程
	var copyErr error
	if log_pull {
		_, copyErr = io.Copy(os.Stdout, out)
	} else {
		_, copyErr = io.Copy(io.Discard, out) // 不需要日志，丢弃即可
	}
	if copyErr != nil {
		return copyErr
	}

	return err
}

// 列举镜像
func (d *DockerClient) ListImages(timeout time.Duration) ([]ImageSummary, error) {
	var imageSummaries []ImageSummary

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	images, err := d.cli.ImageList(ctx, client.ImageListOptions{})
	if err != nil {
		return nil, err
	}

	for _, image := range images.Items {
		imageSummaries = append(imageSummaries, ImageSummary{
			ID:         image.ID,
			SharedSize: image.SharedSize,
			RepoTags:   image.RepoTags,
		})
	}

	return imageSummaries, nil
}

// 判断容器是否存在
// @param id 容器ID
// @param timeout 操作超时时间
// @return bool 是否存在
// @return error 如果判断失败，返回错误
func (d *DockerClient) ContainerExists(id string, timeout time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := d.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{
		Size: false,
	})
	return err == nil, nil
}

// 通过容器名获得容器 id
// @param name 容器名
// @param timeout 操作超时时间
// @return string 容器ID
// @return error 如果获取失败，返回错误
func (d *DockerClient) GetContainerID(name string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	info, err := d.cli.ContainerInspect(ctx, name, client.ContainerInspectOptions{
		Size: false,
	})
	if err != nil {
		return "", err
	}
	return info.Container.ID, nil
}

// 运行容器，并拿到退出结果
// @param image 镜像名称
// @param name 容器名称
// @param timeout 操作超时时间
// @return string 容器ID
// @return error 如果运行失败，返回错误
func (d *DockerClient) RunContainer(image string, name string, timeout time.Duration) (string, error) {
	exists, err := d.ContainerExists(name, timeout)
	if err == nil && exists {
		con_id, err := d.GetContainerID(name, timeout)
		if err != nil {
			return "", err
		}
		return con_id, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	resp_create, err := d.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Tty:       true,
			OpenStdin: true,
		},
		Image: image,
		Name:  name,
	})
	if err != nil {
		return "", err
	}

	con_id := resp_create.ID
	_, err = d.cli.ContainerStart(ctx, con_id, client.ContainerStartOptions{})
	if err != nil {
		return "", err
	}
	return con_id, nil
}

// 停止容器
// @param id 容器ID
// @param timeout 操作超时时间
// @return error 如果停止失败，返回错误
func (d *DockerClient) StopContainer(id string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := d.cli.ContainerStop(ctx, id, client.ContainerStopOptions{})
	if err != nil {
		return err
	}
	return nil
}

// 删除容器，这个接口是 remove -f，并且移出相关卷等
// @param id 容器ID
// @param timeout 操作超时时间
// @return error 如果删除失败，返回错误
func (d *DockerClient) RemoveContainer(id string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := d.cli.ContainerRemove(ctx, id, client.ContainerRemoveOptions{
		RemoveVolumes: true,
		Force:         true,
	})
	if err != nil {
		return err
	}
	return nil
}

// 通过容器名获得容器 id
// @param name 容器名
// @param time 操作超时时间
// @return error 错误信息
func (d *DockerClient) GetContainerName(id string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	info, err := d.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{
		Size: false, // 统计文件系统信息 should not be used unless needed
	})
	if err != nil {
		return "", err
	}
	return info.Container.Name, nil
}

// 通过容器名获得容器 id
// @param name 容器名
// @param timeout 操作超时时间
// @return string 容器名
// @return error 如果获取失败，返回错误
func (d *DockerClient) GetContainerId(name string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	info, err := d.cli.ContainerInspect(ctx, name, client.ContainerInspectOptions{
		Size: false,
	})
	if err != nil {
		return "", err
	}
	return info.Container.ID, nil
}

// 执行命令
// @param id 容器ID
// @param command 命令
// @param working_dir 工作目录
// @param timeout 操作超时时间
// @return string 标准输出
// @return int64 退出码
// @return string 标准错误
// @return error 错误信息
func (d *DockerClient) ExecCommand(id string, command []string, working_dir string, timeout time.Duration) (string, int64, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	resp_create, err := d.cli.ExecCreate(ctx, id, client.ExecCreateOptions{
		TTY:          false,
		AttachStdout: true,
		AttachStderr: true,
		WorkingDir:   working_dir,
		Cmd:          command,
	})
	if err != nil {
		return "", -1, "", err
	}

	exec_id := resp_create.ID
	resp_attach, err := d.cli.ExecAttach(ctx, exec_id, client.ExecAttachOptions{})
	if err != nil {
		return "", -1, "", err
	}
	resp_reader := resp_attach.HijackedResponse.Reader

	stdout := bytes.Buffer{}
	stderr := bytes.Buffer{}
	_, err = stdcopy.StdCopy(&stdout, &stderr, resp_reader)
	if err != nil {
		return "", -1, "", err
	}

	resp_inspect, err := d.cli.ExecInspect(ctx, exec_id, client.ExecInspectOptions{})
	if err != nil {
		return "", -1, "", err
	}
	return stdout.String(), int64(resp_inspect.ExitCode), stderr.String(), nil
}

// Close 关闭 docker 客户端
// @return error 如果关闭失败，返回错误
func (d *DockerClient) Close() {
	if d.cli != nil {
		d.cli.Close()
	}
}
