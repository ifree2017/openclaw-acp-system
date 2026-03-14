
import json
import sys

def json_to_text(json_file):
    with open(json_file, "r", encoding="utf-8") as f:
        data = json.load(f)
    
    priority_keys = ("reply", "message", "text", "output", "content")
    
    def first_text(node):
        if isinstance(node, str):
            s = node.strip()
            return s if s else None
        if isinstance(node, list):
            for item in node:
                found = first_text(item)
                if found:
                    return found
            return None
        if isinstance(node, dict):
            for k in priority_keys:
                if k in node:
                    found = first_text(node[k])
                    if found:
                        return found
            for v in node.values():
                found = first_text(v)
                if found:
                    return found
        return None
    
    text = first_text(data)
    if text:
        print(text)
    else:
        print(json.dumps(data, ensure_ascii=False, indent=2))

if __name__ == "__main__":
    if len(sys.argv) > 1:
        json_to_text(sys.argv[1])
