package main

import (
	"errors"
	"fmt"
	"strconv"
	"unicode"
)

// -------------------------- 1. 词法分析器（Lexer）：源码→Token --------------------------
// TokenType 令牌类型：定义脚本的最小有意义单元类型
type TokenType string

const (
	TokenIdent   TokenType = "IDENT"   // 标识符（变量名，如a、b）
	TokenNumber  TokenType = "NUMBER"  // 数字（整数）
	TokenAssign  TokenType = "ASSIGN"  // 赋值号 =
	TokenAdd     TokenType = "ADD"     // 加号 +
	TokenSub     TokenType = "SUB"     // 减号 -
	TokenMul     TokenType = "MUL"     // 乘号 *
	TokenDiv     TokenType = "DIV"     // 除号 /
	TokenMod     TokenType = "MOD"     // 取模 %
	TokenEq      TokenType = "EQ"      // 等于 ==
	TokenNotEq   TokenType = "NOTEQ"   // 不等于 !=
	TokenLt      TokenType = "LT"      // 小于 <
	TokenGt      TokenType = "GT"      // 大于 >
	TokenLtEq    TokenType = "LTEQ"    // 小于等于 <=
	TokenGtEq    TokenType = "GTEQ"    // 大于等于 >=
	TokenSemicol TokenType = "SEMICOL" // 分号 ;
	TokenLParen  TokenType = "LPAREN"  // 左括号 (
	TokenRParen  TokenType = "RPAREN"  // 右括号 )
	TokenLBrace  TokenType = "LBRACE"  // 左大括号 {
	TokenRBrace  TokenType = "RBRACE"  // 右大括号 }
	TokenComma   TokenType = "COMMA"   // 逗号 ,
	TokenPrint   TokenType = "PRINT"   // print关键字
	TokenIf      TokenType = "IF"      // if关键字
	TokenElse    TokenType = "ELSE"    // else关键字
	TokenEOF     TokenType = "EOF"     // 源码结束
)

// Token 令牌：包含类型和值
type Token struct {
	Type  TokenType
	Value string
}

// Lexer 词法分析器
type Lexer struct {
	input        string // 脚本源码
	position     int    // 当前读取位置
	readPosition int    // 下一个读取位置
	currentChar  byte   // 当前读取的字符
}

// NewLexer 新建词法分析器
func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

// readChar 读取下一个字符
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.currentChar = 0 // 0表示EOF
	} else {
		l.currentChar = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
}

// peekChar 预读下一个字符（不移动指针）
func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

// skipWhitespace 跳过空白字符（空格、制表符、换行）
func (l *Lexer) skipWhitespace() {
	for l.currentChar != 0 && unicode.IsSpace(rune(l.currentChar)) {
		l.readChar()
	}
}

// readIdent 读取标识符（字母开头，字母/数字）
func (l *Lexer) readIdent() string {
	position := l.position
	for l.currentChar != 0 && (unicode.IsLetter(rune(l.currentChar)) || unicode.IsDigit(rune(l.currentChar))) {
		l.readChar()
	}
	return l.input[position:l.position]
}

// readNumber 读取数字（整数）
func (l *Lexer) readNumber() string {
	position := l.position
	for l.currentChar != 0 && unicode.IsDigit(rune(l.currentChar)) {
		l.readChar()
	}
	return l.input[position:l.position]
}

// NextToken 获取下一个Token
func (l *Lexer) NextToken() Token {
	var tok Token
	l.skipWhitespace()

	switch l.currentChar {
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TokenEq, Value: "=="}
		} else {
			tok = Token{Type: TokenAssign, Value: "="}
		}
	case '+':
		tok = Token{Type: TokenAdd, Value: "+"}
	case '-':
		tok = Token{Type: TokenSub, Value: "-"}
	case '*':
		tok = Token{Type: TokenMul, Value: "*"}
	case '/':
		tok = Token{Type: TokenDiv, Value: "/"}
	case '%':
		tok = Token{Type: TokenMod, Value: "%"}
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TokenNotEq, Value: "!="}
		} else {
			tok = Token{Type: TokenEOF, Value: string(l.currentChar)}
		}
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TokenLtEq, Value: "<="}
		} else {
			tok = Token{Type: TokenLt, Value: "<"}
		}
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok = Token{Type: TokenGtEq, Value: ">="}
		} else {
			tok = Token{Type: TokenGt, Value: ">"}
		}
	case ';':
		tok = Token{Type: TokenSemicol, Value: ";"}
	case '(':
		tok = Token{Type: TokenLParen, Value: "("}
	case ')':
		tok = Token{Type: TokenRParen, Value: ")"}
	case '{':
		tok = Token{Type: TokenLBrace, Value: "{"}
	case '}':
		tok = Token{Type: TokenRBrace, Value: "}"}
	case ',':
		tok = Token{Type: TokenComma, Value: ","}
	case 0:
		tok = Token{Type: TokenEOF, Value: ""}
	default:
		if unicode.IsLetter(rune(l.currentChar)) {
			ident := l.readIdent()
			// 检查是否为关键字
			if ident == "print" {
				tok = Token{Type: TokenPrint, Value: ident}
			} else if ident == "if" {
				tok = Token{Type: TokenIf, Value: ident}
			} else if ident == "else" {
				tok = Token{Type: TokenElse, Value: ident}
			} else {
				tok = Token{Type: TokenIdent, Value: ident}
			}
			return tok
		} else if unicode.IsDigit(rune(l.currentChar)) {
			tok.Value = l.readNumber()
			tok.Type = TokenNumber
			return tok
		} else {
			tok = Token{Type: TokenEOF, Value: string(l.currentChar)}
		}
	}

	l.readChar()
	return tok
}

// -------------------------- 2. 语法分析器（Parser）：Token流→AST --------------------------
// ASTNode AST节点类型：基础接口
type ASTNode interface {
	NodeType() string // 节点类型
}

// Statement 语句节点：如变量赋值 a=10+2
type Statement interface {
	ASTNode
	stmtNode() // 标记为语句节点
}

// Expression 表达式节点：如10+2、a-5
type Expression interface {
	ASTNode
	exprNode() // 标记为表达式节点
}

// Program 整个脚本程序：包含多个语句
type Program struct {
	Statements []Statement
}

func (p *Program) NodeType() string { return "Program" }

// AssignStmt 赋值语句节点：name=expr
type AssignStmt struct {
	Name  string     // 变量名
	Value Expression // 赋值的表达式
}

func (a *AssignStmt) NodeType() string { return "AssignStmt" }
func (a *AssignStmt) stmtNode()        {}

// PrintStmt 打印语句节点：print(expr)
type PrintStmt struct {
	Value Expression // 要打印的表达式
}

func (p *PrintStmt) NodeType() string { return "PrintStmt" }
func (p *PrintStmt) stmtNode()        {}

// IfStmt 条件语句节点：if condition { consequence } else { alternative }
type IfStmt struct {
	Condition   Expression // 条件表达式
	Consequence []Statement // 条件为真时执行的语句块
	Alternative []Statement // 条件为假时执行的语句块（可选）
}

func (i *IfStmt) NodeType() string { return "IfStmt" }
func (i *IfStmt) stmtNode()        {}

// NumberExpr 数字表达式节点：如10、20
type NumberExpr struct {
	Value int64 // 数字值
}

func (n *NumberExpr) NodeType() string { return "NumberExpr" }
func (n *NumberExpr) exprNode()        {}

// IdentExpr 标识符表达式节点：如a、b（用于读取变量）
type IdentExpr struct {
	Name string // 变量名
}

func (i *IdentExpr) NodeType() string { return "IdentExpr" }
func (i *IdentExpr) exprNode()        {}

// BinOpExpr 二元运算表达式节点：如a+10、(2*3)-5
type BinOpExpr struct {
	Left  Expression // 左表达式
	Op    TokenType  // 运算符
	Right Expression // 右表达式
}

func (b *BinOpExpr) NodeType() string { return "BinOpExpr" }
func (b *BinOpExpr) exprNode()        {}

// BoolExpr 布尔表达式节点：如a==10、x>y
type BoolExpr struct {
	Left  Expression // 左表达式
	Op    TokenType  // 比较运算符
	Right Expression // 右表达式
}

func (b *BoolExpr) NodeType() string { return "BoolExpr" }
func (b *BoolExpr) exprNode()        {}

// Parser 语法分析器
type Parser struct {
	lexer   *Lexer   // 词法分析器
	curTok  Token    // 当前Token
	peekTok Token    // 下一个Token
	errors  []string // 语法错误
}

// NewParser 新建语法分析器
func NewParser(lexer *Lexer) *Parser {
	p := &Parser{lexer: lexer, errors: []string{}}
	// 预读两个Token，初始化curTok和peekTok
	p.nextTok()
	p.nextTok()
	return p
}

// nextTok 移动到下一个Token
func (p *Parser) nextTok() {
	p.curTok = p.peekTok
	p.peekTok = p.lexer.NextToken()
}

// Errors 获取语法错误
func (p *Parser) Errors() []string {
	return p.errors
}

// peekError 记录预读Token错误
func (p *Parser) peekError(t TokenType) {
	msg := fmt.Sprintf("expected next token to be %s, got %s instead", t, p.peekTok.Type)
	p.errors = append(p.errors, msg)
}

// curTokIs 判断当前Token是否为指定类型
func (p *Parser) curTokIs(t TokenType) bool {
	return p.curTok.Type == t
}

// peekTokIs 判断下一个Token是否为指定类型
func (p *Parser) peekTokIs(t TokenType) bool {
	return p.peekTok.Type == t
}

// expectPeek 期望下一个Token为指定类型，若不是则记录错误并返回false
func (p *Parser) expectPeek(t TokenType) bool {
	if p.peekTokIs(t) {
		p.nextTok()
		return true
	}
	p.peekError(t)
	return false
}

// ParseProgram 解析整个脚本程序
func (p *Parser) ParseProgram() *Program {
	program := &Program{}
	program.Statements = []Statement{}

	for !p.curTokIs(TokenEOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		} else {
			// 如果无法解析语句，跳过当前Token避免无限循环
			p.nextTok()
		}
	}

	return program
}

// parseStatement 解析单个语句
func (p *Parser) parseStatement() Statement {
	switch p.curTok.Type {
	case TokenIdent:
		return p.parseAssignStmt()
	case TokenPrint:
		return p.parsePrintStmt()
	case TokenIf:
		return p.parseIfStmt()
	default:
		return nil
	}
}

// parseAssignStmt 解析赋值语句：IDENT = EXPR ;
func (p *Parser) parseAssignStmt() *AssignStmt {
	stmt := &AssignStmt{Name: p.curTok.Value}

	// 期望下一个Token是=
	if !p.expectPeek(TokenAssign) {
		return nil
	}

	// 解析赋值右侧的表达式（不调用nextTok，让parseExpression处理）
	stmt.Value = p.parseExpression(LOWEST)

	// 语句以;结尾（可选）
	if p.peekTokIs(TokenSemicol) {
		p.nextTok()
	}

	return stmt
}

// parsePrintStmt 解析打印语句：print EXPR ;
func (p *Parser) parsePrintStmt() *PrintStmt {
	stmt := &PrintStmt{}

	// 解析表达式（不调用nextTok，让parseExpression处理）
	stmt.Value = p.parseExpression(LOWEST)

	// 语句以;结尾（可选）
	if p.peekTokIs(TokenSemicol) {
		p.nextTok()
	}

	return stmt
}

// parseIfStmt 解析条件语句：if EXPR { STMTS } else { STMTS }
func (p *Parser) parseIfStmt() *IfStmt {
	stmt := &IfStmt{}

	// 解析条件表达式（不调用nextTok，让parseExpression处理）
	stmt.Condition = p.parseExpression(LOWEST)

	// 期望{
	if !p.expectPeek(TokenLBrace) {
		return nil
	}

	// 解析条件为真时的语句块
	stmt.Consequence = p.parseBlockStatement()

	// 检查是否有else分支
	if p.peekTokIs(TokenElse) {
		p.nextTok()
		if !p.expectPeek(TokenLBrace) {
			return nil
		}
		stmt.Alternative = p.parseBlockStatement()
	}

	return stmt
}

// parseBlockStatement 解析语句块：{ STMT1; STMT2; ... }
func (p *Parser) parseBlockStatement() []Statement {
	block := []Statement{}
	p.nextTok() // 跳过{

	for !p.curTokIs(TokenRBrace) && !p.curTokIs(TokenEOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			block = append(block, stmt)
			// parseStatement已经处理了Token，不需要额外调用nextTok
		} else {
			// 跳过无法解析的Token
			p.nextTok()
		}
	}

	// 当前Token应该是}，检查并跳过
	if p.curTokIs(TokenRBrace) {
		p.nextTok()
	} else {
		p.errors = append(p.errors, fmt.Sprintf("expected }, got %s instead", p.curTok.Type))
		return nil
	}

	return block
}

// 运算符优先级：数字越大，优先级越高
const (
	_ int = iota
	LOWEST
	EQUALS      // == !=
	LESSGREATER // > or <
	SUM         // + -
	PRODUCT     // * /
	MOD         // %
	PREFIX      // 前缀表达式（暂未实现）
	CALL        // 函数调用（暂未实现）
)

// opPrecedence 获取运算符的优先级
func (p *Parser) opPrecedence(t TokenType) int {
	switch t {
	case TokenEq, TokenNotEq:
		return EQUALS
	case TokenLt, TokenGt, TokenLtEq, TokenGtEq:
		return LESSGREATER
	case TokenAdd, TokenSub:
		return SUM
	case TokenMul, TokenDiv:
		return PRODUCT
	case TokenMod:
		return MOD
	default:
		return LOWEST
	}
}

// parseExpression 解析表达式（基于优先级的递归下降解析）
func (p *Parser) parseExpression(precedence int) Expression {
	var left Expression
	p.nextTok() // 移动到表达式第一个Token

	switch p.curTok.Type {
	case TokenNumber:
		// 解析数字表达式
		val, err := strconv.ParseInt(p.curTok.Value, 10, 64)
		if err != nil {
			p.errors = append(p.errors, fmt.Sprintf("invalid number: %s", p.curTok.Value))
			return nil
		}
		left = &NumberExpr{Value: val}
	case TokenIdent:
		// 解析标识符表达式（变量）
		left = &IdentExpr{Name: p.curTok.Value}
	case TokenLParen:
		// 解析括号表达式
		left = p.parseExpression(LOWEST)
		if !p.expectPeek(TokenRParen) {
			return nil
		}
	default:
		p.errors = append(p.errors, fmt.Sprintf("unexpected token: %s", p.curTok.Type))
		return nil
	}

	// 处理二元运算（根据优先级）
	for !p.peekTokIs(TokenSemicol) && !p.peekTokIs(TokenRBrace) && precedence < p.opPrecedence(p.peekTok.Type) {
		p.nextTok()
		op := p.curTok.Type
		
		// 判断是比较运算符还是算术运算符
		if op == TokenEq || op == TokenNotEq || op == TokenLt || op == TokenGt || op == TokenLtEq || op == TokenGtEq {
			// 布尔表达式
			right := p.parseExpression(p.opPrecedence(op))
			left = &BoolExpr{Left: left, Op: op, Right: right}
		} else {
			// 算术表达式
			right := p.parseExpression(p.opPrecedence(op))
			left = &BinOpExpr{Left: left, Op: op, Right: right}
		}
	}

	return left
}

// -------------------------- 3. 中间码生成器（IR）：AST→栈式指令集 --------------------------
// OpCode 操作码：栈式虚拟机的指令类型
type OpCode byte

const (
	OpPush  OpCode = iota // 压数字到操作数栈：OpPush + 数字
	OpLoad                // 加载变量到操作数栈：OpLoad + 变量名长度 + 变量名
	OpStore               // 存储栈顶值到变量：OpStore + 变量名长度 + 变量名
	OpAdd                 // 加法：弹出两个数→相加→压栈
	OpSub                 // 减法：弹出b、a→a-b→压栈
	OpMul                 // 乘法：弹出两个数→相乘→压栈
	OpDiv                 // 除法：弹出b、a→a/b→压栈（整数除法）
	OpMod                 // 取模：弹出b、a→a%b→压栈
	OpEq                  // 等于：弹出两个数→相等则压1否则压0
	OpNotEq               // 不等于：弹出两个数→不相等则压1否则压0
	OpLt                  // 小于：弹出b、a→a<b则压1否则压0
	OpGt                  // 大于：弹出b、a→a>b则压1否则压0
	OpLtEq                // 小于等于：弹出b、a→a<=b则压1否则压0
	OpGtEq                // 大于等于：弹出b、a→a>=b则压1否则压0
	OpPrint               // 打印：弹出栈顶值并打印
	OpJumpIfFalse         // 条件跳转：弹出栈顶值，为0则跳转到指定地址
	OpJump                // 无条件跳转到指定地址
	OpHalt                // 程序结束
)

// Instruction 指令：包含操作码和操作数
type Instruction struct {
	Op   OpCode   // 操作码
	Args [][]byte // 操作数（按需存储，如OpPush存数字的字节，OpLoad存变量名）
}

// IRGenerator 中间码生成器
type IRGenerator struct {
	instructions []Instruction // 指令序列
	errors       []string      // 生成错误
}

// NewIRGenerator 新建中间码生成器
func NewIRGenerator() *IRGenerator {
	return &IRGenerator{instructions: []Instruction{}, errors: []string{}}
}

// Errors 获取生成错误
func (ir *IRGenerator) Errors() []string {
	return ir.errors
}

// Instructions 获取指令序列
func (ir *IRGenerator) Instructions() []Instruction {
	return ir.instructions
}

// Emit 发射一条指令
func (ir *IRGenerator) Emit(op OpCode, args ...[]byte) {
	ir.instructions = append(ir.instructions, Instruction{Op: op, Args: args})
}

// Generate 从AST生成中间码
func (ir *IRGenerator) Generate(program *Program) {
	for _, stmt := range program.Statements {
		switch s := stmt.(type) {
		case *AssignStmt:
			// 1. 生成右侧表达式的指令（结果会压到栈顶）
			ir.genExpr(s.Value)
			// 2. 生成存储变量的指令（栈顶值→变量）
			ir.Emit(OpStore, []byte(s.Name))
		case *PrintStmt:
			// 1. 生成表达式的指令
			ir.genExpr(s.Value)
			// 2. 生成打印指令
			ir.Emit(OpPrint)
		case *IfStmt:
			// 1. 生成条件表达式的指令
			ir.genExpr(s.Condition)
			// 2. 生成条件跳转指令（如果条件为假，跳转到else分支）
			falseJumpPos := len(ir.instructions)
			ir.Emit(OpJumpIfFalse, []byte{0, 0, 0, 0}) // 占位符，稍后填充跳转地址
			
			// 3. 生成条件为真时的语句块
			for _, consequenceStmt := range s.Consequence {
				ir.Generate(&Program{Statements: []Statement{consequenceStmt}})
			}
			
			// 4. 如果有else分支，生成跳过else的跳转指令
			var elseJumpPos int
			if len(s.Alternative) > 0 {
				elseJumpPos = len(ir.instructions)
				ir.Emit(OpJump, []byte{0, 0, 0, 0}) // 占位符
			}
			
			// 5. 填充false跳转地址
			falseJumpAddr := len(ir.instructions)
			falseJumpInstr := &ir.instructions[falseJumpPos]
			falseJumpInstr.Args[0] = []byte{byte(falseJumpAddr >> 24), byte(falseJumpAddr >> 16), byte(falseJumpAddr >> 8), byte(falseJumpAddr)}
			
			// 6. 生成else分支的语句块
			if len(s.Alternative) > 0 {
				for _, alternativeStmt := range s.Alternative {
					ir.Generate(&Program{Statements: []Statement{alternativeStmt}})
				}
				// 7. 填充else跳转地址
				elseJumpAddr := len(ir.instructions)
				elseJumpInstr := &ir.instructions[elseJumpPos]
				elseJumpInstr.Args[0] = []byte{byte(elseJumpAddr >> 24), byte(elseJumpAddr >> 16), byte(elseJumpAddr >> 8), byte(elseJumpAddr)}
			}
		default:
			ir.errors = append(ir.errors, fmt.Sprintf("unsupported statement: %s", s.NodeType()))
		}
	}
	// 程序结束指令
	ir.Emit(OpHalt)
}

// genExpr 生成表达式的中间码
func (ir *IRGenerator) genExpr(expr Expression) {
	switch e := expr.(type) {
	case *NumberExpr:
		// 数字：压栈
		ir.Emit(OpPush, []byte(strconv.FormatInt(e.Value, 10)))
	case *IdentExpr:
		// 变量：加载到栈
		ir.Emit(OpLoad, []byte(e.Name))
	case *BinOpExpr:
		// 算术二元运算：先生成左右表达式指令，再生成运算指令
		ir.genExpr(e.Left)
		ir.genExpr(e.Right)
		switch e.Op {
		case TokenAdd:
			ir.Emit(OpAdd)
		case TokenSub:
			ir.Emit(OpSub)
		case TokenMul:
			ir.Emit(OpMul)
		case TokenDiv:
			ir.Emit(OpDiv)
		case TokenMod:
			ir.Emit(OpMod)
		default:
			ir.errors = append(ir.errors, fmt.Sprintf("unsupported operator: %s", e.Op))
		}
	case *BoolExpr:
		// 布尔二元运算：先生成左右表达式指令，再生成比较指令
		ir.genExpr(e.Left)
		ir.genExpr(e.Right)
		switch e.Op {
		case TokenEq:
			ir.Emit(OpEq)
		case TokenNotEq:
			ir.Emit(OpNotEq)
		case TokenLt:
			ir.Emit(OpLt)
		case TokenGt:
			ir.Emit(OpGt)
		case TokenLtEq:
			ir.Emit(OpLtEq)
		case TokenGtEq:
			ir.Emit(OpGtEq)
		default:
			ir.errors = append(ir.errors, fmt.Sprintf("unsupported boolean operator: %s", e.Op))
		}
	default:
		ir.errors = append(ir.errors, fmt.Sprintf("unsupported expression: %s", e.NodeType()))
	}
}

// -------------------------- 4. 栈式虚拟机（VM）：执行中间码 --------------------------
// VM 栈式虚拟机
type VM struct {
	instructions []Instruction    // 待执行指令
	ip           int              // 指令指针（当前执行指令的索引）
	stack        []int64          // 操作数栈（存储临时计算数据）
	env          map[string]int64 // 符号表（存储变量：名→值）
	errors       []string         // 执行错误
}

// NewVM 新建虚拟机
func NewVM(instructions []Instruction) *VM {
	return &VM{
		instructions: instructions,
		ip:           0,
		stack:        []int64{},
		env:          make(map[string]int64),
		errors:       []string{},
	}
}

// Errors 获取执行错误
func (vm *VM) Errors() []string {
	return vm.errors
}

// Env 获取当前符号表（变量及值）
func (vm *VM) Env() map[string]int64 {
	return vm.env
}

// push 压栈
func (vm *VM) push(val int64) {
	vm.stack = append(vm.stack, val)
}

// pop 弹栈：若栈空则记录错误并返回0
func (vm *VM) pop() int64 {
	if len(vm.stack) == 0 {
		vm.errors = append(vm.errors, "stack underflow")
		return 0
	}
	val := vm.stack[len(vm.stack)-1]
	vm.stack = vm.stack[:len(vm.stack)-1]
	return val
}

// Run 执行所有指令
func (vm *VM) Run() {
	for vm.ip < len(vm.instructions) {
		inst := vm.instructions[vm.ip]
		switch inst.Op {
		case OpPush:
			// 压数字：解析操作数为int64→压栈
			numStr := string(inst.Args[0])
			num, err := strconv.ParseInt(numStr, 10, 64)
			if err != nil {
				vm.errors = append(vm.errors, fmt.Sprintf("invalid push value: %s", numStr))
				return
			}
			vm.push(num)
			vm.ip++
		case OpLoad:
			// 加载变量：解析变量名→从符号表取值→压栈
			name := string(inst.Args[0])
			val, ok := vm.env[name]
			if !ok {
				vm.errors = append(vm.errors, fmt.Sprintf("undefined variable: %s", name))
				return
			}
			vm.push(val)
			vm.ip++
		case OpStore:
			// 存储变量：弹栈取value→解析变量名→存入符号表
			val := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			name := string(inst.Args[0])
			vm.env[name] = val
			vm.ip++
		case OpAdd:
			// 加法：弹b→弹a→a+b→压栈
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			vm.push(a + b)
			vm.ip++
		case OpSub:
			// 减法：弹b→弹a→a-b→压栈
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			vm.push(a - b)
			vm.ip++
		case OpMul:
			// 乘法：弹b→弹a→a*b→压栈
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			vm.push(a * b)
			vm.ip++
		case OpDiv:
			// 除法：弹b→弹a→a/b→压栈（整数除法，除零检查）
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if b == 0 {
				vm.errors = append(vm.errors, "division by zero")
				return
			}
			vm.push(a / b)
			vm.ip++
		case OpMod:
			// 取模：弹b→弹a→a%b→压栈
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if b == 0 {
				vm.errors = append(vm.errors, "modulus by zero")
				return
			}
			vm.push(a % b)
			vm.ip++
		case OpEq:
			// 等于：弹b→弹a→相等则压1否则压0
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if a == b {
				vm.push(1)
			} else {
				vm.push(0)
			}
			vm.ip++
		case OpNotEq:
			// 不等于：弹b→弹a→不相等则压1否则压0
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if a != b {
				vm.push(1)
			} else {
				vm.push(0)
			}
			vm.ip++
		case OpLt:
			// 小于：弹b→弹a→a<b则压1否则压0
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if a < b {
				vm.push(1)
			} else {
				vm.push(0)
			}
			vm.ip++
		case OpGt:
			// 大于：弹b→弹a→a>b则压1否则压0
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if a > b {
				vm.push(1)
			} else {
				vm.push(0)
			}
			vm.ip++
		case OpLtEq:
			// 小于等于：弹b→弹a→a<=b则压1否则压0
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if a <= b {
				vm.push(1)
			} else {
				vm.push(0)
			}
			vm.ip++
		case OpGtEq:
			// 大于等于：弹b→弹a→a>=b则压1否则压0
			b := vm.pop()
			a := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if a >= b {
				vm.push(1)
			} else {
				vm.push(0)
			}
			vm.ip++
		case OpPrint:
			// 打印：弹出栈顶值并打印
			val := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			fmt.Printf("%d\n", val)
			vm.ip++
		case OpJumpIfFalse:
			// 条件跳转：弹出栈顶值，为0则跳转到指定地址
			condition := vm.pop()
			if len(vm.errors) > 0 {
				return
			}
			if condition == 0 {
				// 解析跳转地址（4字节）
				if len(inst.Args[0]) != 4 {
					vm.errors = append(vm.errors, "invalid jump address")
					return
				}
				addr := int(inst.Args[0][0])<<24 | int(inst.Args[0][1])<<16 | int(inst.Args[0][2])<<8 | int(inst.Args[0][3])
				vm.ip = addr
			} else {
				vm.ip++
			}
		case OpJump:
			// 无条件跳转到指定地址
			if len(inst.Args[0]) != 4 {
				vm.errors = append(vm.errors, "invalid jump address")
				return
			}
			addr := int(inst.Args[0][0])<<24 | int(inst.Args[0][1])<<16 | int(inst.Args[0][2])<<8 | int(inst.Args[0][3])
			vm.ip = addr
		case OpHalt:
			// 程序结束
			return
		default:
			vm.errors = append(vm.errors, fmt.Sprintf("unsupported opcode: %d", inst.Op))
			return
		}
	}
}

// -------------------------- 5. 解释器入口：整合所有模块 --------------------------
// Interpreter Go脚本解释器
type Interpreter struct{}

// NewInterpreter 新建解释器
func NewInterpreter() *Interpreter {
	return &Interpreter{}
}

// Execute 执行脚本源码
func (i *Interpreter) Execute(source string) (map[string]int64, error) {
	// 1. 词法分析
	lexer := NewLexer(source)
	// 2. 语法分析
	parser := NewParser(lexer)
	program := parser.ParseProgram()
	if len(parser.Errors()) > 0 {
		return nil, errors.New(fmt.Sprintf("syntax errors: %v", parser.Errors()))
	}
	// 3. 中间码生成
	irGen := NewIRGenerator()
	irGen.Generate(program)
	if len(irGen.Errors()) > 0 {
		return nil, errors.New(fmt.Sprintf("ir generate errors: %v", irGen.Errors()))
	}
	// 4. 虚拟机执行
	vm := NewVM(irGen.Instructions())
	vm.Run()
	if len(vm.Errors()) > 0 {
		return nil, errors.New(fmt.Sprintf("vm execute errors: %v", vm.Errors()))
	}
	// 返回变量符号表
	return vm.Env(), nil
}

// -------------------------- 测试主函数 --------------------------
func main() {
	// 新建解释器
	interp := NewInterpreter()
	
	// 测试脚本源码（支持四则运算、比较运算、条件语句、打印语句）
	script := `
		a = 10 + 2 * 3;
		b = a - 5;
		print(a);
		print(b);
		
		if (a > b) {
			print(1);
		} else {
			print(0);
		}
		
		c = (100 / 2) * (a + b);
		d = c % 50;
		print(c);
		print(d);
		
		if (d == 0) {
			print(100);
		} else {
			print(200);
		}
	`
	
	// 执行脚本
	env, err := interp.Execute(script)
	if err != nil {
		fmt.Printf("执行失败：%v\n", err)
		return
	}
	
	// 输出最终变量值
	fmt.Println("\n最终变量值：")
	fmt.Printf("a = %d\n", env["a"]) // 10+2*3=16
	fmt.Printf("b = %d\n", env["b"]) // 16-5=11
	fmt.Printf("c = %d\n", env["c"]) // (50)*(27)=1350
	fmt.Printf("d = %d\n", env["d"]) // 1350%50=0
}
