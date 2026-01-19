# Pre-Renderer Demo 使用示例

## 快速开始

### 1. 安装插件

```bash
# 假设 Helm 插件目录是 ~/.local/share/helm/plugins/
mkdir -p ~/.local/share/helm/plugins/
cp -r /path/to/helm/pkg/prerenderer/testdata/plugins/prerenderer-v1 ~/.local/share/helm/plugins/
chmod +x ~/.local/share/helm/plugins/prerenderer-v1/*.py
chmod +x ~/.local/share/helm/plugins/prerenderer-v1/*.sh
```

### 2. 测试插件

创建一个简单的 chart 进行测试：

```bash
# 创建一个测试 chart
helm create test-chart
cd test-chart

# 使用 pre-renderer 插件
helm install myrelease . --pre-renderer prerenderer-v1 --dry-run
```

### 3. 查看输出

插件会将接收到的内容打印到 stderr，你会看到类似以下的输出：

```
=== Pre-Renderer Demo: Received Content ===

Input JSON:
{
  "chartTemplates": [
    {
      "name": "templates/deployment.yaml",
      "data": "base64-encoded-data..."
    },
    ...
  ],
  "values": {
    "replicaCount": 1,
    "image": {
      "repository": "nginx",
      "tag": "1.16.0"
    }
  },
  "chartMetadata": {
    "name": "test-chart",
    "version": "0.1.0"
  },
  "extraArgs": []
}

=== Parsed Components ===

Chart Templates (count): 5

Values:
{
  "replicaCount": 1,
  "image": {
    "repository": "nginx",
    "tag": "1.16.0"
  }
}

Chart Metadata:
{
  "name": "test-chart",
  "version": "0.1.0"
}

=== Template Details ===
Templates:
  [1] test-chart/templates/deployment.yaml (data size: 1234 bytes)
  [2] test-chart/templates/service.yaml (data size: 567 bytes)
  ...
```

### 4. 传递额外参数

```bash
helm install myrelease . \
  --pre-renderer prerenderer-v1 \
  --pre-renderer-args debug \
  --pre-renderer-args verbose \
  --dry-run
```

### 5. 在实际安装中使用

```bash
# 注意：pre-renderer 会修改 chart 和 values，然后进行渲染
helm install myrelease . --pre-renderer prerenderer-v1
```

## 自定义插件

你可以基于这个 demo 创建自己的 pre-renderer 插件。关键点：

1. **读取输入**：从 stdin 读取 JSON 格式的输入
2. **处理数据**：可以修改 `chartTemplates` 和 `values`
3. **输出结果**：向 stdout 输出 JSON 格式的结果

### 示例：添加自定义资源

```python
#!/usr/bin/env python3
import json
import sys
import base64

input_data = json.load(sys.stdin)

# 获取现有的 templates 和 values
templates = input_data.get('chartTemplates', [])
values = input_data.get('values', {})

# 创建一个新的 ConfigMap 模板
new_template = {
    "name": "templates/custom-configmap.yaml",
    "data": base64.b64encode(b"""
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ .Release.Name }}-custom
data:
  key: {{ .Values.customKey | default "default-value" }}
""").decode('utf-8')
}

# 添加到模板列表
templates.append(new_template)

# 修改 values
values['customKey'] = 'my-custom-value'

# 输出结果
output = {
    "chartTemplates": templates,
    "values": values
}

print(json.dumps(output))
```

## 调试技巧

1. **查看完整输入**：插件会将完整输入打印到 stderr
2. **测试 JSON 解析**：确保你的插件能正确解析 JSON
3. **验证输出格式**：确保输出是有效的 JSON，包含 `chartTemplates` 和 `values`
4. **使用 dry-run**：在 `--dry-run` 模式下测试，不会实际部署

## 常见问题

### Q: 插件没有执行？
A: 检查插件目录和权限：
```bash
ls -la ~/.local/share/helm/plugins/prerenderer-v1/
chmod +x ~/.local/share/helm/plugins/prerenderer-v1/demo.py
```

### Q: JSON 解析错误？
A: 确保从 stdin 读取完整输入，不要使用 `readline()`，使用 `sys.stdin.read()`

### Q: 输出格式错误？
A: 确保输出是有效的 JSON，并且包含 `chartTemplates` 和 `values` 字段

### Q: 如何查看 stderr 输出？
A: 在 Helm 命令中，stderr 会直接输出到终端。如果使用脚本，可以重定向：
```bash
helm install myrelease . --pre-renderer prerenderer-v1 2>debug.log
```
