import { useCallback, useState } from "react";
import { useDropzone } from "react-dropzone";
import { Upload, X, CheckCircle } from "lucide-react";
import { filesApi } from "../api/files";
import { cn } from "../lib/utils";

interface UploadZoneProps {
  folderId?: string;
  onSuccess?: () => void;
}

interface UploadItem {
  file: File;
  progress: "pending" | "uploading" | "done" | "error";
  error?: string;
}

export function UploadZone({ folderId, onSuccess }: UploadZoneProps) {
  const [items, setItems] = useState<UploadItem[]>([]);

  const upload = useCallback(
    async (files: File[]) => {
      const newItems = files.map((f) => ({ file: f, progress: "pending" as const }));
      setItems((prev) => [...prev, ...newItems]);

      for (let i = 0; i < files.length; i++) {
        const file = files[i];
        setItems((prev) =>
          prev.map((it) => (it.file === file ? { ...it, progress: "uploading" } : it))
        );
        try {
          await filesApi.upload(file, folderId);
          setItems((prev) =>
            prev.map((it) => (it.file === file ? { ...it, progress: "done" } : it))
          );
        } catch {
          setItems((prev) =>
            prev.map((it) =>
              it.file === file ? { ...it, progress: "error", error: "Ошибка загрузки" } : it
            )
          );
        }
      }
      onSuccess?.();
    },
    [folderId, onSuccess]
  );

  const { getRootProps, getInputProps, isDragActive } = useDropzone({ onDrop: upload });

  return (
    <div className="space-y-3">
      <div
        {...getRootProps()}
        className={cn(
          "border-2 border-dashed rounded-xl p-8 text-center cursor-pointer transition-colors",
          isDragActive
            ? "border-brand-500 bg-brand-50"
            : "border-gray-300 hover:border-brand-400 hover:bg-gray-50"
        )}
      >
        <input {...getInputProps()} />
        <Upload className="w-8 h-8 mx-auto mb-3 text-gray-400" />
        <p className="text-sm font-medium text-gray-700">
          {isDragActive ? "Отпустите файлы" : "Перетащите файлы или нажмите"}
        </p>
        <p className="text-xs text-gray-500 mt-1">Максимум 500 МБ на файл</p>
      </div>

      {items.length > 0 && (
        <div className="space-y-2">
          {items.map((item, i) => (
            <div key={i} className="flex items-center gap-3 p-3 bg-white rounded-lg border border-gray-200">
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-gray-900 truncate">{item.file.name}</p>
              </div>
              {item.progress === "uploading" && (
                <div className="w-4 h-4 border-2 border-brand-500 border-t-transparent rounded-full animate-spin" />
              )}
              {item.progress === "done" && <CheckCircle className="w-4 h-4 text-green-500" />}
              {item.progress === "error" && <X className="w-4 h-4 text-red-500" />}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
