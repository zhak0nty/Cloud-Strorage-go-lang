import {
  FileText, Image, Video, Music, Archive, FileSpreadsheet,
  File, FileCode,
} from "lucide-react";
import { getMimeIcon } from "../../lib/utils";

export function FileIcon({ mimeType, className = "w-5 h-5" }: { mimeType: string; className?: string }) {
  const type = getMimeIcon(mimeType);
  const props = { className };
  switch (type) {
    case "image":       return <Image {...props} />;
    case "video":       return <Video {...props} />;
    case "audio":       return <Music {...props} />;
    case "pdf":         return <FileText {...props} />;
    case "archive":     return <Archive {...props} />;
    case "doc":         return <FileText {...props} />;
    case "spreadsheet": return <FileSpreadsheet {...props} />;
    default:            return <File {...props} />;
  }
  return <FileCode {...props} />;
}
