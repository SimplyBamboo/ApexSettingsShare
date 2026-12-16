package main

import "strings"

type node struct {
	key   string
	value string
	list  []*node
	group bool
}

func (n *node) get(key string) *node {
	for _, c := range n.list {
		if strings.EqualFold(c.key, key) {
			return c
		}
	}
	return nil
}

func (n *node) path(keys ...string) *node {
	cur := n
	for _, k := range keys {
		next := cur.get(k)
		if next == nil {
			next = &node{key: k, group: true}
			cur.list = append(cur.list, next)
		}
		cur = next
	}
	return cur
}

func (n *node) set(key, value string) {
	if c := n.get(key); c != nil && !c.group {
		c.value = value
		return
	}
	n.list = append(n.list, &node{key: key, value: value})
}

func readVdf(s string) *node {
	s = strings.TrimPrefix(s, "\xef\xbb\xbf")
	root := &node{group: true}
	stack := []*node{root}
	key := ""
	haveKey := false
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '{':
			i++
			n := &node{key: key, group: true}
			top := stack[len(stack)-1]
			top.list = append(top.list, n)
			stack = append(stack, n)
			haveKey = false
		case c == '}':
			i++
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		default:
			var word string
			if c == '"' {
				i++
				start := i
				for i < len(s) && s[i] != '"' {
					if s[i] == '\\' {
						i++
					}
					i++
				}
				if i > len(s) {
					i = len(s)
				}
				word = s[start:i]
				i++
			} else {
				start := i
				for i < len(s) && !strings.ContainsRune(" \t\r\n{}\"", rune(s[i])) {
					i++
				}
				word = s[start:i]
				if strings.HasPrefix(word, "[") {
					continue
				}
			}
			if !haveKey {
				key = word
				haveKey = true
			} else {
				top := stack[len(stack)-1]
				top.list = append(top.list, &node{key: key, value: word})
				haveKey = false
			}
		}
	}
	return root
}

func writeVdf(root *node) string {
	var b strings.Builder
	var write func(n *node, depth int)
	write = func(n *node, depth int) {
		tabs := strings.Repeat("\t", depth)
		if n.group {
			b.WriteString(tabs + "\"" + n.key + "\"\n" + tabs + "{\n")
			for _, c := range n.list {
				write(c, depth+1)
			}
			b.WriteString(tabs + "}\n")
		} else {
			b.WriteString(tabs + "\"" + n.key + "\"\t\t\"" + n.value + "\"\n")
		}
	}
	for _, c := range root.list {
		write(c, 0)
	}
	return b.String()
}
