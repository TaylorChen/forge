package pb

import (
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
)

// Generate runs protoc with go and (optional) grpc-gateway plugins.
func Generate(protoDir, goOut string, withGateway bool) error {
	files := []string{}
	if err := filepath.WalkDir(protoDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".proto" {
			return nil
		}
		files = append(files, path)
		return nil
	}); err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no .proto files found in %s", protoDir)
	}
	args := []string{"-I", protoDir, "--go_out=paths=source_relative:" + goOut, "--go-grpc_out=paths=source_relative:" + goOut}
	if withGateway {
		args = append(args, "--grpc-gateway_out=paths=source_relative:"+goOut)
	}
	args = append(args, files...)
	cmd := exec.Command("protoc", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("protoc: %v, %s", err, string(out))
	}
	return nil
}
