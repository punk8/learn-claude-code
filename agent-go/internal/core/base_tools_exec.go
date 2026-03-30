package core

func FileToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		BashTool(),
		ReadFileTool(),
		WriteFileTool(),
		EditFileTool(),
	}
}

func RunBaseTool(fileTools *FileTools, block ContentBlock) string {
	switch block.Name {
	case "bash":
		command, _ := MustString(block.Input, "command")
		return fileTools.RunBash(command)
	case "read_file":
		path, _ := MustString(block.Input, "path")
		limit := OptionalInt(block.Input, "limit", 0)
		return fileTools.RunRead(path, limit)
	case "write_file":
		path, _ := MustString(block.Input, "path")
		content, _ := MustString(block.Input, "content")
		return fileTools.RunWrite(path, content)
	case "edit_file":
		path, _ := MustString(block.Input, "path")
		oldText, _ := MustString(block.Input, "old_text")
		newText, _ := MustString(block.Input, "new_text")
		return fileTools.RunEdit(path, oldText, newText)
	default:
		return "Unknown tool: " + block.Name
	}
}
