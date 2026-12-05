//
// Copyright (c) 2026 Markku Rossi
//
// All rights reserved.
//

package fdt

import (
	"bytes"
	"fmt"
)

// Node describes a device tree node.
type Node struct {
	Name       string
	Properties []Property
	Children   []*Node
}

// NewNode creates a new node with name.
func NewNode(name string) *Node {
	return &Node{
		Name: name,
	}
}

// NewAddrNode creates a new node with name and unit address.
func NewAddrNode(name string, addr uint64) *Node {
	return NewNode(fmt.Sprintf("%s@%x", name, addr))
}

func (n *Node) addChild(child *Node) *Node {
	n.Children = append(n.Children, child)
	return child
}

// ChildNode adds a child node with name.
func (n *Node) ChildNode(name string) *Node {
	return n.addChild(NewNode(name))
}

// ChildAddrNode adds a child node with name and unit address.
func (n *Node) ChildAddrNode(name string, addr uint64) *Node {
	return n.addChild(NewAddrNode(name, addr))
}

func (n *Node) addProperty(p Property) {
	n.Properties = append(n.Properties, p)
}

// Prop adds an empty property.
func (n *Node) Prop(name string) *Node {
	n.addProperty(&prop{
		name: name,
	})
	return n
}

// PropU32 adds a 32-bit integer property.
func (n *Node) PropU32(name string, v uint32) *Node {
	n.addProperty(&propU32{
		name: name,
		v:    v,
	})
	return n
}

// PropU64 adds a 64-bit integer property.
func (n *Node) PropU64(name string, v uint64) *Node {
	n.addProperty(&propU64{
		name: name,
		v:    v,
	})
	return n
}

// PropStr adds a string property.
func (n *Node) PropStr(name, v string) *Node {
	n.addProperty(&propStr{
		name: name,
		v:    v,
	})
	return n
}

// PropArr adds an encoded array property with uint32 elements.
func (n *Node) PropArr(name string, arr ...uint32) *Node {
	n.addProperty(&propArr{
		name: name,
		arr:  arr,
	})
	return n
}

// PropArrU64 adds an encoded array property with uint64 elements.
func (n *Node) PropArrU64(name string, arr ...uint64) *Node {
	var au32 []uint32

	for _, v := range arr {
		au32 = append(au32, uint32(v>>32))
		au32 = append(au32, uint32(v))
	}

	n.addProperty(&propArr{
		name: name,
		arr:  au32,
	})
	return n
}

// PropStrLst adds a string list property.
func (n *Node) PropStrLst(name string, lst ...string) *Node {
	n.addProperty(&propStrLst{
		name: name,
		lst:  lst,
	})
	return n
}

func (n *Node) flatten(fdt *FDT, o *bytes.Buffer) {
	o.Write(tagBeginNode)
	o.Write([]byte(n.Name))
	o.WriteByte(0)
	align(o, 4)

	for _, prop := range n.Properties {
		o.Write(tagProp)
		prop.flatten(fdt, o)
	}

	for _, child := range n.Children {
		child.flatten(fdt, o)
	}

	o.Write(tagEndNode)
}
