import api from './api';
import { uploadDirect } from './directUpload';

export const MAX_IMAGE_BYTES = 2 * 1024 * 1024;
export const IMAGE_TYPES = ['image/png', 'image/jpeg', 'image/gif', 'image/webp'];

/** Uploads a markdown image for any signed-in user; it then shows in "My images". */
export async function uploadImage(file: File): Promise<string> {
    const direct = await uploadDirect('/user/uploads/image/sign', file,
        key => api.post<{ url: string }>('/user/markdown/image/commit', { key, name: file.name }));
    if (direct) return direct.data.url;
    const form = new FormData();
    form.append('image', file);
    return (await api.post<{ url: string }>('/user/markdown/image', form, {
        headers: { 'Content-Type': 'multipart/form-data' },
    })).data.url;
}

/** The pasted or dropped images. Cells copied from a spreadsheet carry both text
 * and a picture of themselves: the text is what was meant. */
export const imagesOf = (data: DataTransfer): File[] =>
    data.getData('text/plain') ? [] : Array.from(data.files).filter(f => f.type.startsWith('image/'));

export const imageMarkdown = (name: string, url: string) =>
    `![${name.replace(/\.[^.]+$/, '').replace(/[[\]]/g, '') || 'image'}](${url})`;

export interface UserImage {
    id: number;
    url: string;
    name: string;
    created_at: string;
    /** Codes of the problems, among those the user can edit, that show the image. */
    used_in: string[];
}

export const userImageApi = {
    list: async (page: number) =>
        (await api.get<{ images: UserImage[]; total: number; page: number; page_size: number }>(`/user/images?page=${page}`)).data,
    remove: (id: number) => api.delete(`/user/images/${id}`),
};
