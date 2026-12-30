import { marked } from 'marked';

export interface ImportedMarkdownResult {
  title: string;
  markdown: string;
  html: string;
}

export interface ImportedDocxResult {
  title: string;
  html: string;
}

/** 去除文件扩展名，用作无标题文档的默认标题 */
function stripExtension(filename: string): string {
  return filename.replace(/\.[^/.]+$/, '').trim();
}

/**
 * 解析 Markdown 文件（.md）：
 * - 提取首个 ATX 一级标题（# 标题）作为建议标题，无则回退文件名
 * - 返回原始 Markdown 与 HTML 两种格式，适配 Markdown / 富文本两种编辑器
 */
export async function parseMarkdownFile(file: File): Promise<ImportedMarkdownResult> {
  const raw = await file.text();
  const headingMatch = raw.match(/^\s*#\s+(.+?)\s*$/m);
  const title = headingMatch?.[1]?.trim() || stripExtension(file.name);
  const html = await marked.parse(raw);
  return {
    title,
    markdown: raw,
    html: typeof html === 'string' ? html : '',
  };
}

/**
 * 解析 Word 文档（.docx）：
 * - 按需动态加载 mammoth（避免增大首屏包体积）
 * - 转换为语义化 HTML；优先取文件名作为默认标题
 */
export async function parseDocxFile(file: File): Promise<ImportedDocxResult> {
  const arrayBuffer = await file.arrayBuffer();
  const mammoth = await import('mammoth');
  const result = await mammoth.convertToHtml({ arrayBuffer });
  return {
    title: stripExtension(file.name),
    html: result.value || '',
  };
}
