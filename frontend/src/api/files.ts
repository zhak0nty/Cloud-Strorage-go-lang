import { client } from "./client";

export interface FileItem {
  id: string;
  name: string;
  folder_id: string | null;
  size_bytes: number;
  mime_type: string;
  created_at: string;
  updated_at: string;
}

export interface FolderItem {
  id: string;
  name: string;
  parent_id: string | null;
  created_at: string;
  updated_at: string;
}

export interface FolderContents {
  folder?: FolderItem;
  folders: FolderItem[];
  files: FileItem[];
}

export const filesApi = {
  listFolder: (folderId?: string) =>
    client.get<FolderContents>(
      folderId ? `/folders/${folderId}` : "/folders/root"
    ),

  createFolder: (name: string, parent_id?: string) =>
    client.post<FolderItem>("/folders", { name, parent_id }),

  renameFolder: (id: string, name: string) =>
    client.patch<FolderItem>(`/folders/${id}`, { name }),

  deleteFolder: (id: string) => client.delete(`/folders/${id}`),

  upload: (file: File, folderId?: string) => {
    const form = new FormData();
    form.append("file", file);
    if (folderId) form.append("folder_id", folderId);
    return client.post<FileItem>("/files/upload", form, {
      headers: { "Content-Type": "multipart/form-data" },
    });
  },

  getInfo: (id: string) => client.get<FileItem>(`/files/${id}/info`),

  getDownloadURL: (id: string) =>
    client.get<{ url: string }>(`/files/${id}/download`),

  rename: (id: string, name: string) =>
    client.patch<FileItem>(`/files/${id}`, { name }),

  move: (id: string, folder_id: string | null) =>
    client.patch<FileItem>(`/files/${id}`, { folder_id }),

  delete: (id: string) => client.delete(`/files/${id}`),

  search: (q: string) =>
    client.get<FileItem[]>("/files/search", { params: { q } }),
};
