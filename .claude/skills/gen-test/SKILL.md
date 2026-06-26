---
name: gen-test
description: Generate Go test cases for a specified package or function
disable-model-invocation: true
---

为指定的 Go 包或函数生成测试用例。

## 输入

参数：包路径（如 `internal/hosts`）或函数名（如 `ParseLine`）。无参数时提示用户提供。

## 执行步骤

1. 读取目标代码，分析公开函数签名和逻辑分支
2. 识别边界条件：空值、零值、最大值、错误路径
3. 生成 `_test.go` 文件，遵循项目既有测试风格：
   - 表驱动测试（`[]struct{...}` + `t.Run`）
   - 测试函数名 `TestXxx` 语义清晰
   - 断言用标准库 `t.Errorf` / `t.Fatalf`，不引入外部断言库
4. 运行 `go test -v ./<pkg>/... -run <TestName>` 验证通过
5. 报告生成的测试数量和覆盖的分支

## 约束

- 不修改既有测试文件
- 不引入新的测试依赖
- 测试数据用有意义的示例，不用 `foo`/`bar`
