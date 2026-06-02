import { Download, Trash2, Folder, FolderOpen } from "lucide-react";
import { type FileItem, type FolderItem, filesApi } from "../api/files";
import { client } from "../api/client";
import { FileIcon } from "./ui/FileIcon";
import { formatBytes, formatDate } from "../lib/utils";

interface FileGridProps {
  folders: FolderItem[];
  files: FileItem[];
  onFolderOpen: (id: string) => void;
  onRefresh: () => void;
}

export function FileGrid({ folders, files, onFolderOpen, onRefresh }: FileGridProps) {
  const handleDownload = async (file: FileItem) => {
    // Get presigned URL from backend (auth via JWT), then fetch the file
    // directly from MinIO without adding Authorization header (presigned = self-auth)
    const { data } = await client.get<{ url: string }>(`/files/${file.id}/download`);
    const res = await fetch(data.url); // no Authorization header — MinIO presigned URL
    const blob = await res.blob();
    const objectUrl = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = objectUrl;
    a.download = file.name;
    a.click();
    URL.revokeObjectURL(objectUrl);
  };

  const handleDeleteFile = async (id: string) => {
    if (!confirm("Удалить файл?")) return;
    await filesApi.delete(id);
    onRefresh();
  };

  const handleDeleteFolder = async (id: string) => {
    if (!confirm("Удалить папку?")) return;
    await filesApi.deleteFolder(id);
    onRefresh();
  };

  const isEmpty = folders.length === 0 && files.length === 0;

  if (isEmpty) {
    return (
      <div className="flex flex-col items-center justify-center py-20 text-gray-400">
        <FolderOpen className="w-12 h-12 mb-3" />
        <p className="text-sm">Папка пуста</p>
      </div>
    );
  }

  return (
    <div className="space-y-1">
      {/* Folders */}
      {folders.map((f) => (
        <div
          key={f.id}
          className="group flex items-center gap-3 px-4 py-2.5 rounded-lg hover:bg-gray-100 cursor-pointer"
          onDoubleClick={() => onFolderOpen(f.id)}
        >
          <Folder className="w-5 h-5 text-yellow-500 shrink-0" />
          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium text-gray-900 truncate">{f.name}</p>
          </div>
          <span className="text-xs text-gray-400 w-32 text-right">{formatDate(f.created_at)}</span>
          {/* Always-visible action buttons */}
          <div className="flex items-center gap-1 shrink-0">
            <button
              onClick={(e) => { e.stopPropagation(); handleDeleteFolder(f.id); }}
              className="p-1.5 rounded-md text-gray-400 hover:text-red-600 hover:bg-red-50 transition-colors"
              title="Удалить папку"
            >
              <Trash2 className="w-4 h-4" />
            </button>
          </div>
        </div>
      ))}

      {/* Files */}
      {files.map((f) => (
        <div
          key={f.id}
          className="group flex items-center gap-3 px-4 py-2.5 rounded-lg hover:bg-gray-100"
        >
          <FileIcon mimeType={f.mime_type} className="w-5 h-5 text-gray-400 shrink-0" />
          <div className="flex-1 min-w-0">
            <p className="text-sm font-medium text-gray-900 truncate">{f.name}</p>
            <p className="text-xs text-gray-400">{formatBytes(f.size_bytes)}</p>
          </div>
          <span className="text-xs text-gray-400 w-32 text-right">{formatDate(f.created_at)}</span>
          {/* Always-visible action buttons */}
          <div className="flex items-center gap-1 shrink-0">
            <button
              onClick={() => handleDownload(f)}
              className="p-1.5 rounded-md text-gray-400 hover:text-brand-600 hover:bg-brand-50 transition-colors"
              title="Скачать"
            >
              <Download className="w-4 h-4" />
            </button>
            <button
              onClick={() => handleDeleteFile(f.id)}
              className="p-1.5 rounded-md text-gray-400 hover:text-red-600 hover:bg-red-50 transition-colors"
              title="Удалить"
            >
              <Trash2 className="w-4 h-4" />
            </button>
          </div>
        </div>
      ))}
    </div>
  );
}
