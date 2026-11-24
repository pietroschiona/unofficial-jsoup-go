// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package jsoup

// ForeignNames: SVG and MathML name casing rules, transcribed from
// org/jsoup/parser/ForeignNames.java. Applied by the HTML parser only; the
// XML parser preserves names as written, so the XML pair does not cross it.

var svgTags = []string{
	"altGlyph", "altGlyphDef", "altGlyphItem", "animateColor", "animateMotion",
	"animateTransform", "clipPath", "feBlend", "feColorMatrix", "feComponentTransfer",
	"feComposite", "feConvolveMatrix", "feDiffuseLighting", "feDisplacementMap", "feDistantLight",
	"feDropShadow", "feFlood", "feFuncA", "feFuncB", "feFuncG", "feFuncR",
	"feGaussianBlur", "feImage", "feMerge", "feMergeNode", "feMorphology",
	"feOffset", "fePointLight", "feSpecularLighting", "feSpotLight", "feTile",
	"feTurbulence", "foreignObject", "glyphRef", "linearGradient", "radialGradient", "textPath",
}

var svgAttributes = []string{
	"attributeName", "attributeType", "baseFrequency", "baseProfile", "calcMode",
	"clipPathUnits", "diffuseConstant", "edgeMode", "filterUnits", "glyphRef",
	"gradientTransform", "gradientUnits", "kernelMatrix", "kernelUnitLength", "keyPoints",
	"keySplines", "keyTimes", "lengthAdjust", "limitingConeAngle", "markerHeight",
	"markerUnits", "markerWidth", "maskContentUnits", "maskUnits", "numOctaves",
	"pathLength", "patternContentUnits", "patternTransform", "patternUnits", "pointsAtX",
	"pointsAtY", "pointsAtZ", "preserveAlpha", "preserveAspectRatio", "primitiveUnits",
	"refX", "refY", "repeatCount", "repeatDur", "requiredExtensions",
	"requiredFeatures", "specularConstant", "specularExponent", "spreadMethod", "startOffset",
	"stdDeviation", "stitchTiles", "surfaceScale", "systemLanguage", "tableValues",
	"targetX", "targetY", "textLength", "viewBox", "viewTarget",
	"xChannelSelector", "yChannelSelector", "zoomAndPan",
}

// foreignTagName mirrors ForeignNames.tagName: use the defined SVG case if
// there is one, otherwise lowercase.
func foreignTagName(name, namespace string) string {
	if namespace == nsSVG {
		for _, svgName := range svgTags {
			if equalsIgnoreAsciiCase(svgName, name) {
				return svgName
			}
		}
	}
	return asciiLower(name)
}

// normalizeForeignAttributes mirrors ForeignNames.normalizeAttributes.
func normalizeForeignAttributes(attrs *Attributes, namespace string) {
	if attrs == nil {
		return
	}
	for i := range attrs.list {
		orig := attrs.list[i].key
		adjusted := ""
		if namespace == nsSVG {
			for _, name := range svgAttributes {
				if equalsIgnoreAsciiCase(name, orig) {
					adjusted = name
					break
				}
			}
		} else if namespace == nsMathML && equalsIgnoreAsciiCase(orig, "definitionURL") {
			adjusted = "definitionURL"
		}
		if adjusted == "" {
			adjusted = asciiLower(orig)
		}
		if adjusted != orig {
			attrs.list[i].key = adjusted
		}
	}
}
