# HttpRunner v5 重构进度报告

## 已完成的工作

### 第一阶段：基础准备 (进行中)

#### 1.1 创建新目录结构 ✅
- [x] `internal/core/` - 核心引擎
- [x] `internal/parser/` - 解析器模块
- [x] `internal/step/http/` - HTTP 步骤执行器
- [x] `internal/step/ui/` - UI 步骤执行器
- [x] `internal/extractor/` - 提取器模块
- [x] `internal/validator/` - 校验器模块
- [x] `internal/report/` - 报告生成模块
- [x] `internal/db/` - 数据库操作
- [x] `pkg/model/` - 公共数据模型
- [x] `pkg/plugin/` - 插件接口定义
- [x] `pkg/api/` - 对外 API

#### 1.2 降低 Go 版本要求 ✅
- [x] 修改 `go.mod` 从 `go 1.23` 降至 `go 1.19`
- [x] 移除 `toolchain go1.23.7` 指令
- [x] 验证 `go mod tidy` 成功执行

#### 1.3 迁移数据模型到 pkg/model ✅
- [x] 创建 `pkg/model/testcase.go` (163 行)
  - 提取 `ITestCase` 接口
  - 提取 `IConfig` 接口  
  - 提取 `IStep` 接口
  - 提取 `TestCase` 和 `TestCaseDef` 结构体
  - 提取 `TStep`、`StepConfig`、`ThinkTime` 等配置结构
  - 提取 `Request`、`Validator`、`Transaction` 等业务结构
  - 提取 `TConfig` 基础配置结构

### 待完成的工作

#### 第一阶段剩余任务
- [ ] 迁移 `summary.go` 中的数据结构到 `pkg/model/summary.go`
- [ ] 迁移 `config.go` 中的完整配置到 `pkg/model/config.go`
- [ ] 替换 `step_ui.go:63` 的 panic 为 error 返回
- [ ] 统一日志系统，替换 fmt.Println 为 zerolog
- [ ] 为核心函数添加 context.Context 支持

#### 第二阶段：模块拆分
- [ ] 拆分 `report.go` (3728 行) → `internal/report/`
- [ ] 拆分 `step_ui.go` (1211 行) → `internal/step/ui/`
- [ ] 拆分 `step_request.go` (1237 行) → `internal/step/http/`
- [ ] 精简 `runner.go` (1118 行) → `internal/core/`
- [ ] 重构 `parser.go` (603 行) → `internal/parser/`

#### 第三阶段：插件化设计
- [ ] 定义标准接口 (`pkg/plugin/interfaces.go`)
- [ ] 实现提取器插件系统
- [ ] 实现校验器插件系统

#### 第四阶段：清理优化
- [ ] 删除旧文件
- [ ] 更新导入路径
- [ ] 补充单元测试
- [ ] 性能基准测试

#### 第五阶段：文档与发布
- [ ] 更新架构文档
- [ ] 编写迁移指南
- [ ] 发布 v5.0.0

## 当前状态统计

| 指标 | 当前值 | 目标值 | 状态 |
|------|--------|--------|------|
| 根目录 Go 文件数 | 26 | ≤5 | 🔴 |
| 最大文件行数 | 3728 | ≤500 | 🔴 |
| Go 版本要求 | 1.19 | 1.19 | ✅ |
| pkg/model 文件数 | 1 | 3-5 | 🟡 |
| 测试覆盖率 | 未知 | ≥70% | ❓ |

## 下一步行动

1. **立即**: 完成 `pkg/model` 中 summary 和 config 的迁移
2. **本周**: 开始拆分巨型文件，优先处理 `report.go`
3. **下周**: 完成核心模块重构和错误处理规范化

## 注意事项

- 保持向后兼容性，确保现有测试用例通过
- 所有改动需有对应的单元测试覆盖
- 重大变更需在 MIGRATION.md 中说明
