# 极简go脚本解释器



    原始源码
    ↓ [词法解析 Lexer]
    Token 流
    ↓ [语法解析 Parser]
    抽象语法树（AST）
    ↓ [中间码生成 IR Generator]
    栈式虚拟机指令序列
    ↓ [栈式虚拟机 VM]
    变量表（env） + 控制台标准输出


# 运行

    go run app/main.go