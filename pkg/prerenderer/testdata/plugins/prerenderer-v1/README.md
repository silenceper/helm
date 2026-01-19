# Pre-Renderer Demo Plugin

这是一个 pre-renderer 插件的示例，用于演示如何接收和处理 Helm 的 pre-render 请求。

## 功能

- 接收并打印原始的 chart templates、values 和 chart metadata
- 不做任何修改，直接返回原始内容
- 支持通过 stderr 输出调试信息

## 安装

将插件目录复制到 Helm 的插件目录（通常是 `~/.local/share/helm/plugins/` 或 `$HELM_PLUGINS`）：

```bash
cp -r prerenderer-v1 ~/.local/share/helm/plugins/
```

或者创建符号链接：

```bash
ln -s /path/to/helm/pkg/prerenderer/testdata/plugins/prerenderer-v1 ~/.local/share/helm/plugins/prerenderer-v1
```

## 使用方法

### 方式 1: 使用 Shell 版本（demo.sh，需要 jq）

确保 `demo.sh` 有执行权限：

```bash
chmod +x ~/.local/share/helm/plugins/prerenderer-v1/demo.sh
```

使用插件：

```bash
helm install myrelease ./mychart --pre-renderer prerenderer-v1
```

### 方式 2: 使用简化 Shell 版本（demo-simple.sh，无需依赖）

修改 `plugin.yaml` 中的命令：

```yaml
runtimeConfig:
  platformCommand:
  - command: "${HELM_PLUGIN_DIR}/demo-simple.sh"
```

确保 `demo-simple.sh` 有执行权限：

```bash
chmod +x ~/.local/share/helm/plugins/prerenderer-v1/demo-simple.sh
```

### 方式 3: 使用 Python 版本（demo.py，推荐）

修改 `plugin.yaml` 中的命令：

```yaml
runtimeConfig:
  platformCommand:
  - command: "${HELM_PLUGIN_DIR}/demo.py"
```

确保 `demo.py` 有执行权限：

```bash
chmod +x ~/.local/share/helm/plugins/prerenderer-v1/demo.py
```

Python 版本功能最完整，推荐使用。

## 传递额外参数

```bash
helm install myrelease ./mychart \
  --pre-renderer prerenderer-v1 \
  --pre-renderer-args arg1 \
  --pre-renderer-args arg2
```

## 在 Dry-Run 模式下使用

```bash
helm install myrelease ./mychart \
  --pre-renderer prerenderer-v1 \
  --dry-run
```

## 输入格式

插件从 stdin 接收 JSON 格式的输入：

```json
{
  "chartTemplates": [
    {
      "name": "templates/deployment.yaml",
      "data": "base64-encoded-content"
    }
  ],
  "values": {
    "key": "value"
  },
  "chartMetadata": {
    "name": "mychart",
    "version": "1.0.0"
  },
  "extraArgs": ["arg1", "arg2"]
}
```

## 输出格式

插件需要向 stdout 输出 JSON 格式的响应：

```json
{
  "chartTemplates": [
    {
      "name": "templates/deployment.yaml",
      "data": "base64-encoded-content"
    }
  ],
  "values": {
    "key": "value"
  }
}
```

## 调试

插件的调试信息会输出到 stderr，包括：
- 接收到的完整 JSON 输入
- 解析后的各个组件
- 模板列表和详细信息

## 依赖

- Shell 版本：需要 `jq` 命令（用于 JSON 处理）
- Python 版本：需要 Python 3.x
