package tools

import (
	"context"
	"os"

	"adb-mcp/internal/adb"
	"adb-mcp/internal/util"
)

type pullInput struct {
	DeviceID   string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	RemotePath string `json:"remotePath" jsonschema:"remote path under allowed storage roots"`
	LocalPath  string `json:"localPath" jsonschema:"local destination path"`
}

type pushInput struct {
	DeviceID   string `json:"deviceId,omitempty" jsonschema:"optional device serial"`
	LocalPath  string `json:"localPath" jsonschema:"existing local file path"`
	RemotePath string `json:"remotePath" jsonschema:"remote destination path under allowed storage roots"`
}

func (r *registry) registerFileTools() {
	addTool[pullInput](r, "adb_pull", "Pull a file from allowed Android storage paths to a local path.", func(ctx context.Context, in pullInput) map[string]any {
		if err := adb.ValidateRemotePath(in.RemotePath, "pull"); err != nil {
			return util.Fail(err)
		}
		localPath, err := util.AbsClean(in.LocalPath)
		if err != nil {
			return util.Fail(err)
		}
		if err := util.EnsureParent(localPath); err != nil {
			return util.Fail(util.Wrap(util.CodeADBFailed, "failed to create local parent directory", err))
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		if _, err := r.adb.RunADB(ctx, deviceID, "pull", in.RemotePath, localPath); err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"localPath": localPath})
	})

	addTool[pushInput](r, "adb_push", "Push an existing local file into allowed Android storage paths.", func(ctx context.Context, in pushInput) map[string]any {
		if err := adb.ValidateRemotePath(in.RemotePath, "push"); err != nil {
			return util.Fail(err)
		}
		localPath, err := util.AbsClean(in.LocalPath)
		if err != nil {
			return util.Fail(err)
		}
		st, err := os.Stat(localPath)
		if err != nil || st.IsDir() {
			return util.Fail(util.NewError(util.CodeFileNotFound, "local file was not found", map[string]any{"localPath": localPath}))
		}
		deviceID, err := r.adb.ResolveDevice(ctx, in.DeviceID)
		if err != nil {
			return util.Fail(err)
		}
		if _, err := r.adb.RunADB(ctx, deviceID, "push", localPath, in.RemotePath); err != nil {
			return util.Fail(err)
		}
		return util.OK(map[string]any{"remotePath": in.RemotePath})
	})
}
