import { useState, useEffect } from 'react';
import { Download, Loader2, CheckCircle, Info } from 'lucide-react';
import { Button } from '../components/ui/Button';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../components/ui/Card';
import { FileDropzone } from '../components/upload/FileDropzone';
import type { Template, WatermarkResponse } from '../lib/types';
import { clankerTrapApi } from '../lib/api';
import { downloadBlob, blobToDataUrl, formatTimestamp } from '../lib/utils';

interface IssueProps {
  templates: Template[];
  onLoadTemplates: () => Promise<void>;
}

export const Issue: React.FC<IssueProps> = ({ templates, onLoadTemplates }) => {
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [selectedTemplateId, setSelectedTemplateId] = useState<string>('');
  const [isProcessing, setIsProcessing] = useState(false);
  const [watermarkResult, setWatermarkResult] = useState<WatermarkResponse | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Load templates on mount
  useEffect(() => {
    if (templates.length === 0) {
      onLoadTemplates();
    }
  }, [templates.length, onLoadTemplates]);

  // Set default template
  useEffect(() => {
    if (templates.length > 0 && !selectedTemplateId) {
      setSelectedTemplateId(templates[0].template_id);
    }
  }, [templates, selectedTemplateId]);

  // Generate preview URL when watermark result changes
  useEffect(() => {
    if (watermarkResult) {
      blobToDataUrl(watermarkResult.imageBlob)
        .then(setPreviewUrl)
        .catch(console.error);
    } else {
      setPreviewUrl(null);
    }
  }, [watermarkResult]);

  const handleFileSelect = (file: File) => {
    setSelectedFile(file);
    setWatermarkResult(null);
    setError(null);
  };

  const handleFileRemove = () => {
    setSelectedFile(null);
    setWatermarkResult(null);
    setError(null);
  };

  const handleTemplateChange = (templateId: string) => {
    setSelectedTemplateId(templateId);
    setWatermarkResult(null);
    setError(null);
  };

  const handleWatermarkIssue = async () => {
    if (!selectedFile || !selectedTemplateId) return;

    setIsProcessing(true);
    setError(null);

    try {
      const result = await clankerTrapApi.issueWatermark(
        selectedFile,
        selectedTemplateId,
        'dct'
      );
      setWatermarkResult(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to issue watermark');
    } finally {
      setIsProcessing(false);
    }
  };

  const handleDownload = () => {
    if (!watermarkResult || !selectedFile) return;

    const originalName = selectedFile.name;
    const extension = originalName.split('.').pop();
    const baseName = originalName.replace(`.${extension}`, '');
    const filename = `${baseName}_watermarked.${extension}`;

    downloadBlob(watermarkResult.imageBlob, filename);
  };

  const selectedTemplate = templates.find(t => t.template_id === selectedTemplateId);
  const canProcess = selectedFile && selectedTemplateId && !isProcessing;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold">Issue Watermark</h1>
        <p className="text-muted-foreground mt-2">
          Upload an image and select a template to embed a watermark
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Left column: Upload and template selection */}
        <div className="space-y-6">
          {/* File upload */}
          <FileDropzone
            onFileSelect={handleFileSelect}
            onFileRemove={handleFileRemove}
            currentFile={selectedFile || undefined}
            disabled={isProcessing}
            description="Upload the image you want to watermark"
          />

          {/* Template selection */}
          <Card>
            <CardHeader>
              <CardTitle>Select Template</CardTitle>
              <CardDescription>
                Choose the watermark template to embed
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid gap-3">
                {templates.map((template) => (
                  <div
                    key={template.template_id}
                    className={`p-4 border rounded-lg cursor-pointer transition-colors ${
                      selectedTemplateId === template.template_id
                        ? 'border-primary bg-primary/5'
                        : 'border-muted hover:border-muted-foreground/50'
                    }`}
                    onClick={() => handleTemplateChange(template.template_id)}
                  >
                    <div className="flex items-start justify-between">
                      <div>
                        <h4 className="font-medium">{template.name}</h4>
                        <p className="text-sm text-muted-foreground mt-1">
                          {template.prompt.length > 100 
                            ? `${template.prompt.substring(0, 100)}...`
                            : template.prompt
                          }
                        </p>
                      </div>
                      <div className={`w-4 h-4 border-2 rounded-full ${
                        selectedTemplateId === template.template_id
                          ? 'border-primary bg-primary'
                          : 'border-muted-foreground/50'
                      }`} />
                    </div>
                  </div>
                ))}
              </div>

              {selectedTemplate && (
                <div className="mt-4 p-4 bg-muted rounded-lg">
                  <h5 className="font-medium mb-2">Template Details</h5>
                  <p className="text-sm text-muted-foreground">
                    <strong>Prompt:</strong> {selectedTemplate.prompt}
                  </p>
                  <p className="text-sm text-muted-foreground mt-1">
                    <strong>Updated:</strong> {formatTimestamp(selectedTemplate.updated_at)}
                  </p>
                </div>
              )}

              <Button
                onClick={handleWatermarkIssue}
                disabled={!canProcess}
                className="w-full"
                size="lg"
              >
                {isProcessing ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    Processing Watermark...
                  </>
                ) : (
                  'Issue Watermark'
                )}
              </Button>

              {error && (
                <div className="p-4 bg-destructive/10 border border-destructive/20 rounded-lg">
                  <p className="text-sm text-destructive">{error}</p>
                </div>
              )}
            </CardContent>
          </Card>
        </div>

        {/* Right column: Results */}
        <div className="space-y-6">
          {watermarkResult && (
            <>
              {/* Preview */}
              <Card>
                <CardHeader>
                  <div className="flex items-center space-x-2">
                    <CheckCircle className="h-5 w-5 text-green-500" />
                    <CardTitle>Watermarked Image</CardTitle>
                  </div>
                  <CardDescription>
                    Preview of the watermarked image
                  </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  {previewUrl && (
                    <div className="relative">
                      <img
                        src={previewUrl}
                        alt="Watermarked preview"
                        className="max-w-full h-auto max-h-96 rounded-lg border mx-auto"
                      />
                    </div>
                  )}
                  
                  <Button
                    onClick={handleDownload}
                    className="w-full"
                    size="lg"
                  >
                    <Download className="mr-2 h-4 w-4" />
                    Download Watermarked Image
                  </Button>
                </CardContent>
              </Card>

              {/* Metadata */}
              <Card>
                <CardHeader>
                  <div className="flex items-center space-x-2">
                    <Info className="h-5 w-5 text-blue-500" />
                    <CardTitle>Watermark Metadata</CardTitle>
                  </div>
                  <CardDescription>
                    Technical details about the issued watermark
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <div className="space-y-3 text-sm">
                    <div className="grid grid-cols-3 gap-4">
                      <span className="font-medium">Issuance ID:</span>
                      <span className="col-span-2 font-mono text-xs break-all">
                        {watermarkResult.headers['WM-Issuance-Id']}
                      </span>
                    </div>
                    <div className="grid grid-cols-3 gap-4">
                      <span className="font-medium">Algorithm:</span>
                      <span className="col-span-2">
                        {watermarkResult.headers['WM-Algo-Version']}
                      </span>
                    </div>
                    <div className="grid grid-cols-3 gap-4">
                      <span className="font-medium">Template:</span>
                      <span className="col-span-2">
                        {watermarkResult.headers['WM-Template-Id']}
                      </span>
                    </div>
                    <div className="grid grid-cols-3 gap-4">
                      <span className="font-medium">Payload Hash:</span>
                      <span className="col-span-2 font-mono text-xs break-all">
                        {watermarkResult.headers['WM-Payload-Hash']}
                      </span>
                    </div>
                  </div>
                </CardContent>
              </Card>
            </>
          )}

          {!watermarkResult && !isProcessing && (
            <Card className="border-dashed">
              <CardContent className="flex flex-col items-center justify-center py-12 text-center">
                <div className="text-muted-foreground">
                  <div className="text-lg mb-2">Ready to Process</div>
                  <p className="text-sm">
                    Select an image and template to generate a watermarked version
                  </p>
                </div>
              </CardContent>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
};
