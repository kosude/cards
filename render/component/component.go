/*
 * Copyright (c) 2025 Jack Bennett.
 * All Rights Reserved.
 *
 * See the LICENCE file for more information.
 */

package component

import (
	"gitlab.com/kosude/cards/render/style"
)

// General component interface
type IComponent interface {
	// Render the component as an SVG element(s)
	RenderSVG(colours style.Colours, lytCfg style.LayoutCfg) (string, error)

	Width() float32  // Get the component's width
	Height() float32 // Get the component's height
	PosX() float32   // Get the component's X position
	PosY() float32   // Get the component's Y position

	SetPosition(x float32, y float32) // Set the component's position
	SetSize(w float32, h float32)     // Set the component's dimensions
}

// Interface for a component that can have children elements
type IParentComponent interface {
	IComponent

	// Add child component(s) to the component
	AppendChildren(...IComponent)

	// Return a slice of nested components
	GetChildren() []IComponent
}
