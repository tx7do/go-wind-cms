/**
 * Word (.docx) 导入解析模块 —— 文章编辑页单篇导入用。
 *
 * 纯前端解析：mammoth 将 docx 转 HTML，本模块负责清洗（标签白名单）、
 * 结构抽取（标题/摘要）与警告检测（无标题/低清图）。
 * 图片不内联 data URI（多 MB 字符串体积不可接受），而是以
 * `word-import://img/<n>` 占位，上传阶段经既有 uploadImage 管线替换为真实 URL。
 *
 * 已知边界：仅支持 .docx（旧版 .doc 二进制格式 mammoth 不认，前置拒绝）；
 * Word 内嵌图上限即 Word 压缩后的质量（默认 220ppi），低清图仅告警。
 */
import mammoth from 'mammoth';

export type WordImportWarningCode = 'low-res-image' | 'no-title';

export interface WordImportWarning {
  code: WordImportWarningCode;
  /** 命中上下文片段（如低清图尺寸），UI 展示用 */
  context?: string;
}

export type WordImportErrorCode = 'doc-format' | 'parse-failed';

export class WordImportError extends Error {
  code: WordImportErrorCode;
  constructor(code: WordImportErrorCode) {
    super(code);
    this.code = code;
    this.name = 'WordImportError';
  }
}

export interface WordImportImage {
  alt: string;
  blob: Blob;
  /** 压缩后待上传的 File（blob 的 File 形态，文件名已规范化） */
  file: File;
  hash: string;
  height: number;
  width: number;
}

export interface WordImportResult {
  contentHtml: string;
  images: WordImportImage[];
  /** 占位 src（word-import://img/n）→ images 下标；上传阶段据此替换 */
  imageIndexByPlaceholder: Record<string, number>;
  summary: string;
  title: string;
  warnings: WordImportWarning[];
}

const IMAGE_EXT_BY_TYPE: Record<string, string> = {
  'image/bmp': 'bmp',
  'image/gif': 'gif',
  'image/jpeg': 'jpg',
  'image/png': 'png',
  'image/svg+xml': 'svg',
  'image/webp': 'webp',
};

/** 低清阈值：宽度低于此值提示"建议替换高清原图" */
const LOW_RES_WIDTH = 800;

/** 文件名规范化：alt 提取可用词或退回 word-image，附 hash 前 8 位防撞名 */
function buildImageFile(raw: RawImage, hash: string): File {
  const ext = IMAGE_EXT_BY_TYPE[raw.contentType] ?? 'png';
  const stem =
    (raw.alt || '')
      .replace(/\.[^.]+$/, '')
      .replace(/[^\p{L}\p{N}_-]+/gu, '-')
      .replace(/^-+|-+$/g, '')
      .slice(0, 24) || 'word-image';
  return new File([raw.arrayBuffer], `${stem}-${hash.slice(0, 8)}.${ext}`, {
    type: raw.contentType || `image/${ext}`,
  });
}

async function sha256Hex(buffer: ArrayBuffer): Promise<string> {
  if (globalThis.crypto?.subtle) {
    const digest = await crypto.subtle.digest('SHA-256', buffer);
    return Array.from(new Uint8Array(digest))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('');
  }
  // 非安全上下文（http 局域网地址）无 crypto.subtle：降级 FNV-1a 采样，
  // 最坏情况只是同图未去重、多传一次，不影响正确性
  const bytes = new Uint8Array(buffer);
  let hash = 0x811c9dc5;
  const step = Math.max(1, Math.floor(bytes.length / 4096));
  for (let i = 0; i < bytes.length; i += step) {
    hash ^= bytes[i] ?? 0;
    hash = Math.imul(hash, 0x01000193);
  }
  return `fnv${(hash >>> 0).toString(16).padStart(8, '0')}`;
}

async function measureBlob(blob: Blob): Promise<{ height: number; width: number }> {
  try {
    const bitmap = await createImageBitmap(blob);
    const size = { height: bitmap.height, width: bitmap.width };
    bitmap.close();
    return size;
  } catch {
    return { height: 0, width: 0 };
  }
}

/**
 * 标签白名单清洗：
 * - 允许结构性标签通过（属性仅 img[src,alt] 与 a[href]）
 * - b/i 归一为 strong/em；span/div/figure/font/o:p 等解包保留子节点
 * - script/style/注释及空段落（无文本且无图）删除；站内锚点链接（#开头）退化为纯文本
 */
const ALLOWED_TAGS = new Set([
  'A', 'BLOCKQUOTE', 'BR', 'CODE', 'EM', 'H1', 'H2', 'H3', 'H4', 'H5', 'H6',
  'HR', 'IMG', 'LI', 'OL', 'P', 'PRE', 'S', 'STRONG', 'TABLE', 'TBODY',
  'TD', 'TH', 'THEAD', 'TFOOT', 'TR', 'U', 'UL',
]);

function cleanElement(el: Element, doc: Document): Node[] {
  const tag = el.tagName;
  if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'META' || tag === 'LINK') {
    return [];
  }
  const targetTag =
    tag === 'B' ? 'STRONG' : tag === 'I' ? 'EM' : ALLOWED_TAGS.has(tag) ? tag : null;

  if (tag === 'A' && (el.getAttribute('href') || '').startsWith('#')) {
    return Array.from(el.childNodes).flatMap((child) => cleanNode(child, doc));
  }

  if (!targetTag) {
    return Array.from(el.childNodes).flatMap((child) => cleanNode(child, doc));
  }

  const out = doc.createElement(targetTag.toLowerCase());
  if (tag === 'IMG') {
    const src = el.getAttribute('src');
    if (!src) return [];
    out.setAttribute('src', src);
    const alt = el.getAttribute('alt');
    if (alt) out.setAttribute('alt', alt);
  } else if (tag === 'A') {
    const href = el.getAttribute('href');
    if (href) out.setAttribute('href', href);
  }
  for (const child of Array.from(el.childNodes)) {
    for (const node of cleanNode(child, doc)) {
      out.append(node);
    }
  }
  return [out];
}

function cleanNode(node: Node, doc: Document): Node[] {
  if (node.nodeType === Node.TEXT_NODE) {
    return [doc.createTextNode(node.textContent ?? '')];
  }
  if (node.nodeType !== Node.ELEMENT_NODE) {
    return [];
  }
  return cleanElement(node as Element, doc);
}

function sanitizeBody(doc: Document): string {
  const cleaned = doc.createElement('body');
  for (const child of Array.from(doc.body.childNodes)) {
    for (const node of cleanNode(child, doc)) {
      cleaned.append(node);
    }
  }
  // 清洗后二遍：删除空段落（mammoth 已滤一轮，这里兜 span 解包后的残留）
  cleaned.querySelectorAll('p').forEach((p) => {
    if (!p.textContent?.trim() && !p.querySelector('img')) {
      p.remove();
    }
  });
  return cleaned.innerHTML;
}

interface RawImage {
  alt: string;
  arrayBuffer: ArrayBuffer;
  contentType: string;
  placeholder: string;
}

/** 抽取首个 h1 为标题（并从正文移除）+ 其后首个段落为摘要（保留在正文） */
function extractTitleAndSummary(doc: Document): { summary: string; title: string } {
  const h1 = doc.querySelector('h1');
  let title = '';
  let summary = '';
  if (h1) {
    title = (h1.textContent ?? '').replace(/\s+/g, ' ').trim();
    let next = h1.nextElementSibling;
    h1.remove();
    while (next && summary === '') {
      if (next.tagName === 'P') {
        summary = (next.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 200);
        break;
      }
      if (next.tagName.startsWith('H')) break;
      next = next.nextElementSibling;
    }
  }
  return { summary, title };
}

/**
 * 解析 .docx：mammoth 转 HTML → 白名单清洗 → 抽取标题/摘要/图片 → 警告检测。
 * 图片以 `word-import://img/<n>` 占位（同图复用同一占位），经 uploadWordImages 上传替换。
 */
export async function parseWordDocument(file: File): Promise<WordImportResult> {
  if (!/\.docx$/i.test(file.name)) {
    throw new WordImportError('doc-format');
  }

  const rawImages: RawImage[] = [];
  let value: string;
  try {
    const arrayBuffer = await file.arrayBuffer();
    const result = await mammoth.convertToHtml({ arrayBuffer }, {
      convertImage: mammoth.images.imgElement(async (image) => {
        const buf = await image.readAsArrayBuffer();
        const placeholder = `word-import://img/${rawImages.length}`;
        rawImages.push({
          // mammoth 类型未声明 altText，运行时按文档存在与否透传
          alt: (image as { altText?: string }).altText ?? '',
          arrayBuffer: buf,
          contentType: image.contentType,
          placeholder,
        });
        return { src: placeholder };
      }),
    });
    value = result.value;
  } catch (error) {
    if (error instanceof WordImportError) throw error;
    console.error('[WordImport] parse failed:', error);
    throw new WordImportError('parse-failed');
  }

  const warnings: WordImportWarning[] = [];
  const doc = new DOMParser().parseFromString(value, 'text/html');

  const { summary, title } = extractTitleAndSummary(doc);
  if (!title) {
    warnings.push({ code: 'no-title' });
  }

  const contentHtml = sanitizeBody(doc);

  // 图片去重（同 hash 复用同一 WordImportImage，占位各自映射）
  const byHash = new Map<string, { img: WordImportImage; index: number }>();
  const imageIndexByPlaceholder: Record<string, number> = {};
  for (const raw of rawImages) {
    const hash = await sha256Hex(raw.arrayBuffer);
    let entry = byHash.get(hash);
    if (!entry) {
      const blob = new Blob([raw.arrayBuffer], { type: raw.contentType });
      const size = await measureBlob(blob);
      entry = {
        img: {
          alt: raw.alt,
          blob,
          file: buildImageFile(raw, hash),
          hash,
          height: size.height,
          width: size.width,
        },
        index: byHash.size,
      };
      byHash.set(hash, entry);
      if (size.width > 0 && size.width < LOW_RES_WIDTH) {
        warnings.push({
          code: 'low-res-image',
          context: `${size.width}×${size.height}`,
        });
      }
    }
    imageIndexByPlaceholder[raw.placeholder] = entry.index;
  }

  return {
    contentHtml,
    images: [...byHash.values()].map((e) => e.img),
    imageIndexByPlaceholder,
    summary,
    title,
    warnings,
  };
}

/**
 * 上传解析出的图片并替换正文占位 src。压缩由传入的 uploadImage 自理
 * （与编辑器插图同一管线，避免二次压缩）；单张失败不阻断（对应 img 从正文移除）。
 * 返回替换后的正文 HTML 与首张图 URL（作 post 级缩略图候选）。
 */
export async function uploadWordImages(
  result: WordImportResult,
  uploadImage: (file: File) => Promise<string>,
  onProgress?: (done: number, total: number) => void,
): Promise<{ contentHtml: string; thumbnail: string }> {
  const total = result.images.length;
  const urlByHash = new Map<string, string>();
  let done = 0;
  for (const img of result.images) {
    try {
      const url = await uploadImage(img.file);
      if (url) urlByHash.set(img.hash, url);
    } catch (error) {
      console.error('[WordImport] image upload failed:', error);
    }
    done += 1;
    onProgress?.(done, total);
  }

  const doc = new DOMParser().parseFromString(result.contentHtml, 'text/html');
  doc.querySelectorAll('img').forEach((img) => {
    const index = result.imageIndexByPlaceholder[img.getAttribute('src') ?? ''];
    const url = index === undefined ? undefined : urlByHash.get(result.images[index]?.hash ?? '');
    if (url) {
      img.setAttribute('src', url);
    } else {
      img.remove();
    }
  });

  const thumbnail = doc.querySelector('img[src^="http"]')?.getAttribute('src') ?? '';
  return { contentHtml: doc.body.innerHTML, thumbnail };
}
