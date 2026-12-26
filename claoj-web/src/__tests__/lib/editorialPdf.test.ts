import { editorialPdf } from '@/lib/editorialPdf';

const file = { href: 'https://drive.google.com/file/d/a_B-1/view', embed: 'https://drive.google.com/file/d/a_B-1/preview' };

test.each([
    ['preview link', 'https://drive.google.com/file/d/a_B-1/preview', file],
    ['share link', 'https://drive.google.com/file/d/a_B-1/view?usp=sharing', file],
    ['pasted embed code', 'https://drive.google.com/file/d/a_B-1/preview" width="640', file],
    ['folder: link only', 'https://drive.google.com/drive/folders/a_B-1', { href: 'https://drive.google.com/drive/folders/a_B-1' }],
    ['empty', '', null],
    ['missing', undefined, null],
    ['statement text', 'Cho một bảng hình chữ nhật', null],
    ['script', 'javascript:alert(1)', null],
    ['look-alike host', 'https://drive.google.com.evil.example/file/d/a/preview', null],
])('%s', (_name, url, expected) => {
    expect(editorialPdf(url)).toEqual(expected);
});
