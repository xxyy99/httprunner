# HttpRunner v5 重构实施计划

## 执行摘要

**当前状态分析：**
- 根目录 Go 文件：26 个（过于臃肿）
- 最大文件：`report.go` (3728 行)
- 超过 1000 行的文件：3 个 (`report.go`, `step_ui.go`, `step_request.go`)
- 超过 500 行的文件：2 个 (`runner.go`, `parser.go`)
- `panic()` 使用：1 处（需改为 error 返回）
- `fmt.Println` 调试输出：10+ 处（应改用 zerolog）
- TODO/FIXME 标记：8 处
- Context 支持：仅 3 处（严重不足）
- Go 版本要求：1.23（过高，建议降至 1.21）

**重构目标：**
1. 模块化：消除巨型文件，单文件不超过 500 行
2. 标准化：遵循标准 Go 项目布局
3. 健壮性：用 error 替换 panic，全链路 context 支持
4. 可扩展：插件化架构，支持自定义组件

---

## 第一阶段：基础重构（第 1-2 周）

### 1.1 创建新目录结构

```bash
# 创建核心模块目录
mkdir -p internal/core
mkdir -p internal/parser
mkdir -p internal/step/http
mkdir -p internal/step/ui
mkdir -p internal/extractor
mkdir -p internal/validator
mkdir -p internal/report
mkdir -p internal/db

# 创建公共包目录
mkdir -p pkg/model
mkdir -p pkg/plugin
mkdir -p pkg/api
```

### 1.2 迁移数据模型到 pkg/model

**迁移文件清单：**
- `testcase.go` → `pkg/model/testcase.go`
- `config.go` (部分) → `pkg/model/config.go`
- `summary.go` → `pkg/model/summary.go`

**操作步骤：**
1. 提取纯数据结构（无业务逻辑）
2. 更新所有 import 路径
3. 运行测试确保兼容性

**预期结果：**
- `pkg/model/` 包含所有公共数据结构
- 其他模块通过 `pkg/model` 引用统一模型

### 1.3 错误处理规范化

**任务清单：**
1. 替换 `step_ui.go:63` 的 `panic("no mobile device config")` 
   - 改为返回 `error`
   - 调用方处理错误

2. 审查所有可能 panic 的场景：
   - 空指针解引用
   - 数组越界
   - 类型断言失败

**代码示例：**
```go
// 重构前
if deviceConfig == nil {
    panic("no mobile device config")
}

// 重构后
if deviceConfig == nil {
    return nil, errors.New("no mobile device config")
}
```

### 1.4 日志系统统一

**任务清单：**
1. 替换 `step_request.go` 中的 5 处 `fmt.Println`
2. 替换 `step_websocket.go` 中的 5 处 `fmt.Println`
3. 全局搜索并替换所有调试输出

**代码示例：**
```go
// 重构前
fmt.Println("-------------------- request --------------------")
fmt.Println(reqContent)

// 重构后
log.Debug().Str("phase", "request").Msg("-------------------- request --------------------")
log.Debug().Str("content", reqContent).Send()
```

### 1.5 添加 Context 支持

**需要改造的函数：**
1. `runner.go` 中的执行函数
2. `step_request.go` 中的 HTTP 请求
3. `step_ui.go` 中的 UI 操作
4. `report.go` 中的报告生成

**改造模式：**
```go
// 重构前
func (hr *HRP) Run() error { ... }

// 重构后
func (hr *HRP) Run(ctx context.Context) error { ... }
```

---

## 第二阶段：核心模块拆分（第 3-5 周）

### 2.1 拆分 report.go (3728 行 → 多个文件)

**拆分方案：**

```
internal/report/
├── report.go           # 主入口，协调各组件 (<200 行)
├── collector.go        # 数据收集逻辑 (~800 行)
├── renderer.go         # 报告渲染逻辑 (~800 行)
├── stats.go            # 统计分析逻辑 (~600 行)
├── exporter.go         # 导出功能 (~400 行)
└── types.go            # 数据类型定义 (~300 行)
```

**实施步骤：**
1. 创建 `internal/report/types.go` - 提取所有 struct 和 type 定义
2. 创建 `internal/report/collector.go` - 移动数据收集相关函数
3. 创建 `internal/report/stats.go` - 移动统计分析函数
4. 创建 `internal/report/renderer.go` - 移动 HTML/JSON 渲染逻辑
5. 创建 `internal/report/exporter.go` - 移动导出功能
6. 精简 `report.go` 为协调层

### 2.2 拆分 step_ui.go (1211 行 → 按设备类型)

**拆分方案：**

```
internal/step/ui/
├── step_ui.go          # 统一入口和接口定义 (<200 行)
├── android.go          # Android 设备操作 (~400 行)
├── ios.go              # iOS 设备操作 (~400 行)
├── harmony.go          # Harmony 设备操作 (~300 行)
├── browser.go          # 浏览器操作 (~200 行)
└── common.go           # 通用工具函数 (~150 行)
```

### 2.3 拆分 step_request.go (1237 行 → 按生命周期)

**拆分方案：**

```
internal/step/http/
├── step_request.go     # 主入口和流程控制 (<200 行)
├── builder.go          # 请求构建 (~350 行)
├── executor.go         # 请求执行 (~300 行)
├── response.go         # 响应处理 (~300 行)
└── extractor.go        # 提取器集成 (~150 行)
```

### 2.4 精简 runner.go (1118 行 → 核心引擎)

**拆分方案：**

```
internal/core/
├── runner.go           # 核心运行引擎 (<400 行)
├── scheduler.go        # 调度逻辑 (~300 行)
├── context.go          # 运行时上下文 (~200 行)
└── coordinator.go      # 步骤协调器 (~250 行)
```

### 2.5 重构 parser.go (603 行 → 解析器模块)

**拆分方案：**

```
internal/parser/
├── parser.go           # 主解析器入口 (<200 行)
├── yaml.go             # YAML 解析 (~150 行)
├── json.go             # JSON 解析 (~150 行)
└── validator.go        # 用例校验 (~150 行)
```

---

## 第三阶段：插件化与接口设计（第 6 周）

### 3.1 定义标准接口

**文件：`pkg/plugin/interfaces.go`**

```go
// 步骤执行器接口
type IStep interface {
    Execute(ctx context.Context, session *Session) (*StepResult, error)
}

// 提取器接口
type IExtractor interface {
    Extract(response interface{}, variables map[string]interface{}) (map[string]interface{}, error)
}

// 校验器接口
type IValidator interface {
    Validate(actual interface{}, expected interface{}) (bool, error)
}

// 报告生成器接口
type IReporter interface {
    Generate(summary *Summary) error
}
```

### 3.2 实现提取器插件系统

**文件结构：**
```
internal/extractor/
├── extractor.go        # 接口定义和工厂
├── json.go             # JSON 提取器
├── xpath.go            # XPath 提取器
├── regex.go            # 正则提取器
└── custom.go           # 自定义提取器
```

### 3.3 实现校验器插件系统

**文件结构：**
```
internal/validator/
├── validator.go        # 接口定义和工厂
├── equals.go           # 相等校验
├── contains.go         # 包含校验
├── regex.go            # 正则校验
├── greater.go          # 大于校验
└── less.go             # 小于校验
```

---

## 第四阶段：清理与优化（第 7 周）

### 4.1 删除旧文件

**待删除文件列表：**
- `/workspace/report.go` (已迁移到 internal/report)
- `/workspace/step_ui.go` (已迁移到 internal/step/ui)
- `/workspace/step_request.go` (已迁移到 internal/step/http)
- `/workspace/runner.go` (已迁移到 internal/core)
- `/workspace/parser.go` (已迁移到 internal/parser)

### 4.2 更新导入路径

**全局替换示例：**
```bash
# 查找所有需要更新的导入
grep -r '"github.com/httprunner/httprunner/v5"' --include="*.go" | \
  grep -v 'internal\|pkg' | \
  sed 's|v5"|v5/internal/core"|g'
```

### 4.3 降低 Go 版本要求

**修改 `go.mod`：**
```go
// 从
go 1.23.0
toolchain go1.23.7

// 改为
go 1.21.0
```

**验证：**
```bash
go mod tidy
go build ./...
go test ./...
```

### 4.4 补充单元测试

**覆盖率目标：**
- 核心模块 (>80%)：`internal/core`, `internal/parser`
- 步骤模块 (>70%)：`internal/step/*`
- 工具模块 (>60%)：`internal/extractor`, `internal/validator`

**新增测试文件：**
- `internal/core/runner_test.go`
- `internal/report/renderer_test.go`
- `internal/step/http/executor_test.go`

---

## 第五阶段：文档与发布（第 8 周）

### 5.1 更新文档

**需要更新的文档：**
1. `README.md` - 更新项目结构说明
2. `docs/architecture.md` - 更新架构图
3. `docs/dev-instruct.md` - 更新开发指南
4. 新增 `docs/MIGRATION.md` - 迁移指南

### 5.2 提供迁移指南

**MIGRATION.md 内容大纲：**
1. 目录结构变化对照表
2. API 变更说明
3. 代码迁移示例
4. 常见问题解答

### 5.3 发布检查清单

- [ ] 所有测试通过
- [ ] 代码覆盖率达标
- [ ] 文档已更新
- [ ] 示例代码已更新
- [ ] CHANGELOG 已编写
- [ ] 版本号已更新

---

## 风险与应对

### 风险 1：破坏性变更导致用户无法升级

**应对措施：**
- 提供详细的迁移指南
- 保持公共 API 尽可能兼容
- 提供自动化迁移脚本
- 在 v5 版本明确标注为 Major 版本更新

### 风险 2：重构引入回归缺陷

**应对措施：**
- 使用 examples 作为黄金数据集
- 建立完整的回归测试套件
- 分阶段发布，先发布 alpha/beta 版本
- 收集早期用户反馈

### 风险 3：性能下降

**应对措施：**
- 重构前后进行性能基准测试
- 关注关键路径的性能指标
- 针对瓶颈进行优化
- 提供性能调优指南

---

## 成功指标

### 代码质量指标
- [ ] 单文件最大行数 ≤ 500 行
- [ ] 根目录 Go 文件 ≤ 5 个
- [ ] 测试覆盖率 ≥ 70%
- [ ] 无 `panic()` 调用（除测试外）
- [ ] 无 `fmt.Println` 调试输出

### 架构指标
- [ ] 模块间耦合度降低（通过依赖图验证）
- [ ] 接口定义清晰（所有外部依赖通过接口）
- [ ] 支持插件扩展（第三方可实现接口）

### 工程效率指标
- [ ] 新成员上手时间减少 50%
- [ ] Bug 定位时间减少 50%
- [ ] 新功能开发周期减少 30%

---

## 附录：详细任务分解

### Week 1: 基础准备
- [ ] Day 1-2: 创建目录结构，迁移数据模型
- [ ] Day 3-4: 错误处理规范化，日志系统统一
- [ ] Day 5: Context 支持初步改造

### Week 2: 模型与配置
- [ ] Day 1-2: 完成 pkg/model 迁移
- [ ] Day 3-4: 配置管理系统重构
- [ ] Day 5: 第一阶段测试与修复

### Week 3: 报告系统重构
- [ ] Day 1-2: 拆分 report.go
- [ ] Day 3-4: 报告模块测试
- [ ] Day 5: 性能基准测试

### Week 4: 步骤执行器重构
- [ ] Day 1-2: 拆分 step_ui.go
- [ ] Day 3-4: 拆分 step_request.go
- [ ] Day 5: 步骤模块集成测试

### Week 5: 核心引擎重构
- [ ] Day 1-2: 精简 runner.go
- [ ] Day 3-4: 解析器模块重构
- [ ] Day 5: 全链路测试

### Week 6: 插件化设计
- [ ] Day 1-2: 定义标准接口
- [ ] Day 3-4: 实现提取器/校验器插件
- [ ] Day 5: 插件系统测试

### Week 7: 清理优化
- [ ] Day 1-2: 删除旧文件，更新导入
- [ ] Day 3-4: 降低 Go 版本，补充测试
- [ ] Day 5: 性能优化

### Week 8: 发布准备
- [ ] Day 1-2: 文档更新
- [ ] Day 3-4: 迁移指南编写
- [ ] Day 5: 发布 v5.0.0

---

## 联系方式与支持

如有问题或建议，请通过以下方式联系：
- GitHub Issues: https://github.com/httprunner/httprunner/issues
- 讨论区：https://github.com/httprunner/httprunner/discussions
