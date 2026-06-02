import { useState, useCallback } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ChevronRight, FolderPlus, Upload, Home, Search, X } from "lucide-react";
import { filesApi } from "../api/files";
import { FileGrid } from "../components/FileGrid";
import { UploadZone } from "../components/UploadZone";
import { Button } from "../components/ui/Button";
import { Input } from "../components/ui/Input";

interface Crumb { id: string; name: string }

export function DrivePage() {
  const qc = useQueryClient();
  const [stack, setStack] = useState<Crumb[]>([]);
  const [showUpload, setShowUpload] = useState(false);
  const [searchQ, setSearchQ] = useState("");
  const [searching, setSearching] = useState(false);

  const currentFolder = stack[stack.length - 1];

  const { data, isLoading } = useQuery({
    queryKey: ["folder", currentFolder?.id ?? "root"],
    queryFn: () => filesApi.listFolder(currentFolder?.id).then((r) => r.data),
  });

  const { data: searchResults } = useQuery({
    queryKey: ["search", searchQ],
    queryFn: () => filesApi.search(searchQ).then((r) => r.data),
    enabled: searchQ.length > 1,
  });

  const refresh = useCallback(() => {
    qc.invalidateQueries({ queryKey: ["folder", currentFolder?.id ?? "root"] });
  }, [qc, currentFolder]);

  const openFolder = (id: string) => {
    const folder = data?.folders.find((f) => f.id === id);
    if (folder) setStack((s) => [...s, { id: folder.id, name: folder.name }]);
  };

  const goToCrumb = (idx: number) => {
    if (idx === -1) setStack([]);
    else setStack((s) => s.slice(0, idx + 1));
  };

  const handleCreateFolder = async () => {
    const name = prompt("Название папки:");
    if (!name?.trim()) return;
    await filesApi.createFolder(name.trim(), currentFolder?.id);
    refresh();
  };

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <header className="flex items-center justify-between px-6 h-14 border-b border-gray-200 bg-white gap-4 shrink-0">
        {/* Breadcrumbs */}
        <nav className="flex items-center gap-1 text-sm min-w-0">
          <button onClick={() => goToCrumb(-1)} className="flex items-center gap-1 text-gray-500 hover:text-gray-900">
            <Home className="w-4 h-4" /> Мои файлы
          </button>
          {stack.map((crumb, i) => (
            <span key={crumb.id} className="flex items-center gap-1">
              <ChevronRight className="w-4 h-4 text-gray-400" />
              <button
                onClick={() => goToCrumb(i)}
                className={`hover:text-gray-900 truncate max-w-[140px] ${i === stack.length - 1 ? "text-gray-900 font-medium" : "text-gray-500"}`}
              >
                {crumb.name}
              </button>
            </span>
          ))}
        </nav>

        {/* Actions */}
        <div className="flex items-center gap-2 shrink-0">
          {searching ? (
            <div className="flex items-center gap-2">
              <Input
                placeholder="Поиск файлов..."
                value={searchQ}
                onChange={(e) => setSearchQ(e.target.value)}
                className="w-48"
                autoFocus
              />
              <button onClick={() => { setSearching(false); setSearchQ(""); }}>
                <X className="w-4 h-4 text-gray-500" />
              </button>
            </div>
          ) : (
            <Button variant="ghost" size="sm" onClick={() => setSearching(true)}>
              <Search className="w-4 h-4" /> Поиск
            </Button>
          )}
          <Button variant="secondary" size="sm" onClick={handleCreateFolder}>
            <FolderPlus className="w-4 h-4" /> Папка
          </Button>
          <Button size="sm" onClick={() => setShowUpload(!showUpload)}>
            <Upload className="w-4 h-4" /> Загрузить
          </Button>
        </div>
      </header>

      {/* Body */}
      <div className="flex-1 overflow-auto p-6 space-y-4">
        {showUpload && (
          <div className="bg-white rounded-xl border border-gray-200 p-4">
            <UploadZone folderId={currentFolder?.id} onSuccess={() => { refresh(); setShowUpload(false); }} />
          </div>
        )}

        {searchQ.length > 1 ? (
          <div>
            <p className="text-sm text-gray-500 mb-3">
              Результаты поиска для «{searchQ}»: {searchResults?.length ?? 0} файлов
            </p>
            <FileGrid
              folders={[]}
              files={searchResults ?? []}
              onFolderOpen={openFolder}
              onRefresh={refresh}
            />
          </div>
        ) : isLoading ? (
          <div className="flex items-center justify-center py-20">
            <div className="w-6 h-6 border-2 border-brand-500 border-t-transparent rounded-full animate-spin" />
          </div>
        ) : (
          <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
            <div className="px-4 py-2 border-b border-gray-100 flex items-center gap-4 text-xs font-medium text-gray-500 uppercase tracking-wider">
              <span className="flex-1">Имя</span>
              <span className="w-32 text-right">Дата</span>
              <span className="w-20" />
            </div>
            <FileGrid
              folders={data?.folders ?? []}
              files={data?.files ?? []}
              onFolderOpen={openFolder}
              onRefresh={refresh}
            />
          </div>
        )}
      </div>
    </div>
  );
}
