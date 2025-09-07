import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

// Format file size in human-readable format
export function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 Bytes';
  const k = 1024;
  const sizes = ['Bytes', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// Format duration in human-readable format
export function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`;
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
  return `${Math.floor(ms / 60000)}m ${Math.floor((ms % 60000) / 1000)}s`;
}

// Validate image file
export function isValidImageFile(file: File, supportedFormats: string[] = ['image/jpeg', 'image/png']): boolean {
  return supportedFormats.includes(file.type);
}

// Generate a random idempotency key
export function generateIdempotencyKey(): string {
  return `clnk_${Date.now()}_${Math.random().toString(36).substring(2, 15)}`;
}

// Extract request ID from response headers
export function extractRequestId(headers: Headers): string | undefined {
  return headers.get('x-request-id') || headers.get('req-id') || undefined;
}

// Extract trace ID from response headers  
export function extractTraceId(headers: Headers): string | undefined {
  return headers.get('x-trace-id') || headers.get('trace-id') || undefined;
}

// Parse error response
export async function parseErrorResponse(response: Response): Promise<string> {
  try {
    const error = await response.json();
    return error.error || error.message || `HTTP ${response.status}: ${response.statusText}`;
  } catch {
    return `HTTP ${response.status}: ${response.statusText}`;
  }
}

// Convert blob to data URL for preview
export function blobToDataUrl(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = reject;
    reader.readAsDataURL(blob);
  });
}

// Download blob as file
export function downloadBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}

// Format timestamp for display
export function formatTimestamp(timestamp: string): string {
  try {
    return new Date(timestamp).toLocaleString();
  } catch {
    return timestamp;
  }
}

// Truncate text with ellipsis
export function truncateText(text: string, maxLength: number): string {
  if (text.length <= maxLength) return text;
  return text.substring(0, maxLength - 3) + '...';
}
