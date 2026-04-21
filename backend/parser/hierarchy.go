package parser

import (
	"strings"

	"github.com/google/uuid"
)

// HierarchicalBlock represents a block with parent-child relationships
type HierarchicalBlock struct {
	UUID        string
	ParentUUID  *string
	Content     string
	RawContent  string
	Level       int
	OrderIndex  int
	PageRefs    []string
	Hashtags    []string
	Status      string
	Children    []*HierarchicalBlock
}

// BuildHierarchy converts flat lines into hierarchical block structure
func BuildHierarchy(lines []string) []*HierarchicalBlock {
	if len(lines) == 0 {
		return nil
	}

	// Stack to track parent blocks at each level
	// stack[0] is a sentinel root node
	stack := []*HierarchicalBlock{{Level: -1}}
	var rootBlocks []*HierarchicalBlock

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Skip empty lines and non-bullet lines
		if trimmed == "" || !strings.HasPrefix(trimmed, "-") {
			continue
		}

		// Calculate indentation level (number of leading spaces/tabs)
		level := countIndentation(line)

		// Create block
		block := &HierarchicalBlock{
			UUID:       uuid.New().String(),
			RawContent: line,
			Level:      level,
			OrderIndex: i,
			Children:   []*HierarchicalBlock{},
		}

		// Parse content
		parsed := parseLine(line)
		block.Content = parsed.Content
		block.PageRefs = parsed.PageRefs
		block.Hashtags = parsed.Hashtags
		block.Status = parsed.Status

		// Pop stack until we find the parent
		// Parent is the last block with level < current level
		for len(stack) > 1 && stack[len(stack)-1].Level >= level {
			stack = stack[:len(stack)-1]
		}

		// Set parent
		parent := stack[len(stack)-1]
		if parent.Level >= 0 {
			// Real parent (not sentinel)
			parentUUID := parent.UUID
			block.ParentUUID = &parentUUID
			parent.Children = append(parent.Children, block)
		} else {
			// Top-level block (parent is sentinel)
			rootBlocks = append(rootBlocks, block)
		}

		// Push current block onto stack
		stack = append(stack, block)
	}

	return rootBlocks
}

// countIndentation returns the indentation level (0, 1, 2, ...)
// Assumes 2 spaces or 1 tab per level
func countIndentation(line string) int {
	level := 0
	for _, char := range line {
		if char == ' ' {
			level++
		} else if char == '\t' {
			level += 2 // Treat tab as 2 spaces
		} else {
			break
		}
	}
	// Convert space count to level (2 spaces = 1 level)
	return level / 2
}

// FlattenHierarchy converts hierarchical blocks to flat list (DFS order)
func FlattenHierarchy(blocks []*HierarchicalBlock) []*HierarchicalBlock {
	var flat []*HierarchicalBlock

	var dfs func(*HierarchicalBlock)
	dfs = func(block *HierarchicalBlock) {
		flat = append(flat, block)
		for _, child := range block.Children {
			dfs(child)
		}
	}

	for _, block := range blocks {
		dfs(block)
	}

	return flat
}

// GetBlockDepth returns the depth of a block in the tree
func GetBlockDepth(block *HierarchicalBlock, allBlocks map[string]*HierarchicalBlock) int {
	depth := 0
	current := block

	for current.ParentUUID != nil {
		depth++
		parent, exists := allBlocks[*current.ParentUUID]
		if !exists {
			break
		}
		current = parent
	}

	return depth
}

// RenumberOrderIndexes updates order_index for siblings to be sequential
func RenumberOrderIndexes(blocks []*HierarchicalBlock) {
	// Group blocks by parent
	byParent := make(map[string][]*HierarchicalBlock)

	for _, block := range blocks {
		parentKey := "root"
		if block.ParentUUID != nil {
			parentKey = *block.ParentUUID
		}
		byParent[parentKey] = append(byParent[parentKey], block)
	}

	// Renumber each group
	for _, siblings := range byParent {
		for i, block := range siblings {
			block.OrderIndex = i
		}
	}
}
