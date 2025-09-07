import axios from 'axios';
import type { AxiosInstance, AxiosResponse } from 'axios';
import type { 
  Template,
  WatermarkResponse,
  WatermarkHeaders,
  ExtractionResult,
  HealthResponse,
  RequestDebugInfo
} from './types';
import { extractRequestId, extractTraceId, parseErrorResponse, generateIdempotencyKey } from './utils';

class ClankerTrapApi {
  private client: AxiosInstance;
  private baseURL: string;

  constructor() {
    // In development, use relative URLs to go through Vite proxy
    // In production, use explicit base URL
    this.baseURL = import.meta.env.DEV ? '' : (import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080');
    
    this.client = axios.create({
      baseURL: this.baseURL,
      timeout: 30000, // 30 second timeout
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Add request interceptor for debugging
    this.client.interceptors.request.use((config) => {
      console.log(`API Request: ${config.method?.toUpperCase()} ${config.url}`);
      return config;
    });

    // Add response interceptor for error handling and debugging
    this.client.interceptors.response.use(
      (response) => {
        const debugInfo = this.extractDebugInfo(response);
        console.log(`API Response: ${response.status} ${response.config.url}`, debugInfo);
        return response;
      },
      (error) => {
        console.error('API Error:', error);
        throw error;
      }
    );
  }

  private extractDebugInfo(response: AxiosResponse): RequestDebugInfo {
    const headers = response.headers;
    return {
      requestId: extractRequestId(new Headers(headers as Record<string, string>)),
      traceId: extractTraceId(new Headers(headers as Record<string, string>)),
      spanId: headers['x-span-id'] || headers['span-id'],
      duration: headers['x-duration-ms'] ? parseInt(headers['x-duration-ms']) : undefined,
    };
  }

  // Health endpoints
  async checkHealth(): Promise<HealthResponse> {
    const response = await this.client.get<HealthResponse>('/healthz');
    return response.data;
  }

  async checkReadiness(): Promise<HealthResponse> {
    const response = await this.client.get<HealthResponse>('/readyz');
    return response.data;
  }

  // Get available templates
  async getTemplates(): Promise<Template[]> {
    const response = await this.client.get<Template[]>('/api/v1/templates');
    return response.data;
  }

  // Issue watermark (with idempotency)
  async issueWatermark(
    file: File,
    templateId: string,
    scheme: string = 'dct',
    idempotencyKey?: string
  ): Promise<WatermarkResponse> {
    const formData = new FormData();
    formData.append('image', file);
    formData.append('template_id', templateId);
    formData.append('scheme', scheme);

    const headers: Record<string, string> = {
      'Content-Type': 'multipart/form-data',
    };

    // Add idempotency key as form field
    if (idempotencyKey) {
      formData.append('idempotency_key', idempotencyKey);
    } else {
      formData.append('idempotency_key', generateIdempotencyKey());
    }

    try {
      const response = await this.client.post('/api/v1/watermark', formData, {
        headers,
        responseType: 'blob',
      });

      // Extract watermark headers
      const watermarkHeaders: WatermarkHeaders = {
        'WM-Issuance-Id': response.headers['wm-issuance-id'] || '',
        'WM-Algo-Version': response.headers['wm-algo-version'] || '',
        'WM-Template-Id': response.headers['wm-template-id'] || '',
        'WM-Payload-Hash': response.headers['wm-payload-hash'] || '',
      };

      return {
        imageBlob: response.data,
        headers: watermarkHeaders,
      };
    } catch (error) {
      if (axios.isAxiosError(error) && error.response) {
        const errorMessage = await parseErrorResponse(error.response as unknown as Response);
        throw new Error(errorMessage);
      }
      throw error;
    }
  }

  // Extract watermark (verify)
  async extractWatermark(file: File): Promise<ExtractionResult> {
    const formData = new FormData();
    formData.append('image', file);

    try {
      const response = await this.client.post<ExtractionResult>('/api/v1/extract', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });

      return response.data;
    } catch (error) {
      if (axios.isAxiosError(error) && error.response) {
        const errorMessage = await parseErrorResponse(error.response as unknown as Response);
        throw new Error(errorMessage);
      }
      throw error;
    }
  }

  // Get upload constraints from environment
  getUploadConstraints() {
    return {
      maxFileMB: parseInt(import.meta.env.VITE_MAX_FILE_SIZE || '10'),
      maxDimPx: parseInt(import.meta.env.VITE_MAX_DIM_PX || '8000'),
      supportedFormats: ['image/jpeg', 'image/png'],
    };
  }
}

// Export singleton instance
export const clankerTrapApi = new ClankerTrapApi();
export default clankerTrapApi;
