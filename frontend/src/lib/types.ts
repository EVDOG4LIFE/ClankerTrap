// API Types based on the ClankerTrap specification

export interface Template {
  template_id: string;
  name: string;
  prompt: string;
  active: boolean;
  tags?: string;
  updated_at: string;
}

export interface TemplatesResponse {
  templates: Template[];
}

// Watermark issuance request
export interface WatermarkRequest {
  file: File;
  template_id: string;
  scheme?: 'dct'; // Only DCT-QIM for POC
}

// Headers returned from watermark endpoint
export interface WatermarkHeaders {
  'WM-Issuance-Id': string;
  'WM-Algo-Version': string;
  'WM-Template-Id': string;
  'WM-Payload-Hash': string;
}

// Watermark issuance response (binary image data + headers)
export interface WatermarkResponse {
  imageBlob: Blob;
  headers: WatermarkHeaders;
}

// Payload fields returned by extraction
export interface PayloadFields {
  ver: string; // "WM1"
  tenant_id: string; // "t_local" for POC
  template_id: string;
  issued_at: string; // RFC3339 UTC
  expiry: string | null; // null for POC
  nonce: string;
  asset_digest: string; // "sha256:<hex>"
  policy_hash: string; // "sha256:<hex>"
}

// Extraction result from verify endpoint
export interface ExtractionResult {
  present: boolean;
  scheme?: string; // "dct"
  algo_version?: string; // "dct_qim_v1"
  payload_b64?: string;
  payload_fields?: PayloadFields;
  signature_valid?: boolean;
  bit_error_rate?: number;
}

// API Error responses
export interface ApiError {
  error: string;
  code: number;
  correlation_id?: string;
  details?: string;
}

// Upload constraints
export interface UploadConstraints {
  maxFileMB: number;
  maxDimPx: number;
  supportedFormats: string[];
}

// Health endpoints
export interface HealthResponse {
  status: 'ok' | 'error';
  timestamp: string;
  version?: string;
}

// File upload status
export interface FileUploadState {
  file: File | null;
  uploading: boolean;
  progress: number;
  error: string | null;
}

// Tab navigation
export type TabType = 'issue' | 'verify' | 'templates';

// Request state for debugging
export interface RequestDebugInfo {
  requestId?: string;
  traceId?: string;
  spanId?: string;
  duration?: number;
}

// Toast notification types
export interface ToastNotification {
  id: string;
  type: 'success' | 'error' | 'warning' | 'info';
  title: string;
  message?: string;
  duration?: number;
}
