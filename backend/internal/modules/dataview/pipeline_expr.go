package dataview

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// evalExpression avalia expressões aritméticas simples com nomes de coluna
// (ex.: "QTDE - QTDE_RECEBIDA", "(QTDE - QTDE_RECEBIDA) * VALOR").
func evalExpression(expr string, env map[string]any) (any, error) {
	p := &exprParser{input: strings.TrimSpace(expr), env: env}
	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.rest()) != "" {
		return nil, fmt.Errorf("%w: sobra %q", ErrPipelineExpressaoInvalida, p.rest())
	}
	return value, nil
}

type exprParser struct {
	input string
	pos   int
	env   map[string]any
}

func (p *exprParser) rest() string {
	if p.pos >= len(p.input) {
		return ""
	}
	return p.input[p.pos:]
}

func (p *exprParser) skipSpaces() {
	for p.pos < len(p.input) && unicode.IsSpace(rune(p.input[p.pos])) {
		p.pos++
	}
}

func (p *exprParser) peek() byte {
	p.skipSpaces()
	if p.pos >= len(p.input) {
		return 0
	}
	return p.input[p.pos]
}

func (p *exprParser) consume(ch byte) bool {
	if p.peek() == ch {
		p.pos++
		return true
	}
	return false
}

func (p *exprParser) parseExpr() (float64, error) {
	left, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '+':
			p.pos++
			right, err := p.parseTerm()
			if err != nil {
				return 0, err
			}
			left += right
		case '-':
			p.pos++
			right, err := p.parseTerm()
			if err != nil {
				return 0, err
			}
			left -= right
		default:
			return left, nil
		}
	}
}

func (p *exprParser) parseTerm() (float64, error) {
	left, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '*':
			p.pos++
			right, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			left *= right
		case '/':
			p.pos++
			right, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			if right == 0 {
				return 0, fmt.Errorf("%w: divisão por zero", ErrPipelineExpressaoInvalida)
			}
			left /= right
		default:
			return left, nil
		}
	}
}

func (p *exprParser) parseFactor() (float64, error) {
	switch p.peek() {
	case '+':
		p.pos++
		return p.parseFactor()
	case '-':
		p.pos++
		value, err := p.parseFactor()
		if err != nil {
			return 0, err
		}
		return -value, nil
	case '(':
		p.pos++
		value, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if !p.consume(')') {
			return 0, fmt.Errorf("%w: esperava )", ErrPipelineExpressaoInvalida)
		}
		return value, nil
	default:
		return p.parseAtom()
	}
}

func (p *exprParser) parseAtom() (float64, error) {
	p.skipSpaces()
	if p.pos >= len(p.input) {
		return 0, fmt.Errorf("%w: expressão incompleta", ErrPipelineExpressaoInvalida)
	}

	if unicode.IsDigit(rune(p.input[p.pos])) || p.input[p.pos] == '.' {
		start := p.pos
		for p.pos < len(p.input) && (unicode.IsDigit(rune(p.input[p.pos])) || p.input[p.pos] == '.') {
			p.pos++
		}
		return strconv.ParseFloat(p.input[start:p.pos], 64)
	}

	if unicode.IsLetter(rune(p.input[p.pos])) || p.input[p.pos] == '_' {
		start := p.pos
		for p.pos < len(p.input) {
			r := rune(p.input[p.pos])
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
				p.pos++
				continue
			}
			break
		}
		name := p.input[start:p.pos]
		value, ok := p.env[strings.ToLower(name)]
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrPipelineColunaInexistente, name)
		}
		n, ok := asFloat(value)
		if !ok {
			return 0, fmt.Errorf("%w: coluna %s não é numérica", ErrPipelineExpressaoInvalida, name)
		}
		return n, nil
	}

	return 0, fmt.Errorf("%w: caractere inesperado %q", ErrPipelineExpressaoInvalida, p.input[p.pos])
}
