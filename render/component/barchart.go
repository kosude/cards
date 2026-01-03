/*
 * Copyright (c) 2025 Jack Bennett.
 * All Rights Reserved.
 *
 * See the LICENCE file for more information.
 */

package component

import (
	"gitlab.com/kosude/cards/render"
	"gitlab.com/kosude/cards/render/style"
)

// Bar chart component
type BarChart struct {
	posX float32 // X position
	posY float32 // Y position
}

// Create a new bar chart component
func NewBarChart() *BarChart {
	return &BarChart{}
}

// Data to be passed to the barchart.xml template when rendering
type barChartRenderData struct {
	render.Data
}

// Render the bar chart as an SVG partial
func (b *BarChart) RenderSVG(colours style.Colours, lytCfg style.LayoutCfg) (string, error) {
	data := barChartRenderData{
		Data: render.Data{
			Colours:   colours,
			LayoutCfg: lytCfg,

			Width: 100,
			PosX:  b.posX,
			PosY:  b.posY,
		},
	}

	barChartTpl, err := render.FromTemplate("barchart.xml", data)
	if err != nil {
		return "", err
	}

	return barChartTpl, nil
}

// Get the bar chart's width
func (b *BarChart) Width() float32 {
	// TODO
	return 0
}

// Get the bar chart's height
func (b *BarChart) Height() float32 {
	// TODO
	return 24
}

// Get the bar chart's X position
func (b *BarChart) PosX() float32 {
	return b.posX
}

// Get the bar chart's Y position
func (b *BarChart) PosY() float32 {
	return b.posY
}

// Set the bar chart's position
func (b *BarChart) SetPosition(x float32, y float32) {
	b.posX = x
	b.posY = y
}

// Set the bar chart's dimensions
func (b *BarChart) SetSize(w float32, h float32) {
	// TODO
}
