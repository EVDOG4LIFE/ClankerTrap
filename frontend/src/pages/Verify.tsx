import { useState } from 'react';
import { Search, Loader2, CheckCircle, XCircle, AlertTriangle, Info } from 'lucide-react';
import { Button } from '../components/ui/Button';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../components/ui/Card';
import { FileDropzone } from '../components/upload/FileDropzone';
import type { ExtractionResult } from '../lib/types';
import { clankerTrapApi } from '../lib/api';
import { formatTimestamp } from '../lib/utils';

export const Verify: React.FC = () => {
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [isProcessing, setIsProcessing] = useState(false);
  const [verificationResult, setVerificationResult] = useState<ExtractionResult | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleFileSelect = (file: File) => {
    setSelectedFile(file);
    setVerificationResult(null);
    setError(null);
  };

  const handleFileRemove = () => {
    setSelectedFile(null);
    setVerificationResult(null);
    setError(null);
  };

  const handleVerifyWatermark = async () => {
    if (!selectedFile) return;

    setIsProcessing(true);
    setError(null);

    try {
      const result = await clankerTrapApi.extractWatermark(selectedFile);
      setVerificationResult(result);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to verify watermark');
    } finally {
      setIsProcessing(false);
    }
  };

  const getStatusIcon = () => {
    if (!verificationResult) return null;

    if (verificationResult.present) {
      if (verificationResult.signature_valid) {
        return <CheckCircle className="h-5 w-5 text-green-500" />;
      } else {
        return <AlertTriangle className="h-5 w-5 text-yellow-500" />;
      }
    } else {
      return <XCircle className="h-5 w-5 text-red-500" />;
    }
  };

  const getStatusMessage = () => {
    if (!verificationResult) return '';

    if (verificationResult.present) {
      if (verificationResult.signature_valid) {
        return 'Valid watermark detected';
      } else {
        return 'Watermark detected but signature invalid';
      }
    } else {
      return 'No watermark detected';
    }
  };

  const getBitErrorRateColor = (ber?: number) => {
    if (ber === undefined) return 'text-muted-foreground';
    if (ber <= 0.02) return 'text-green-600';
    if (ber <= 0.05) return 'text-yellow-600';
    return 'text-red-600';
  };

  const canProcess = selectedFile && !isProcessing;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold">Verify Watermark</h1>
        <p className="text-muted-foreground mt-2">
          Upload an image to check for embedded watermarks and verify their authenticity
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Left column: Upload and verification */}
        <div className="space-y-6">
          {/* File upload */}
          <FileDropzone
            onFileSelect={handleFileSelect}
            onFileRemove={handleFileRemove}
            currentFile={selectedFile || undefined}
            disabled={isProcessing}
            description="Upload the image you want to verify"
          />

          {/* Verify button */}
          <Card>
            <CardHeader>
              <CardTitle>Verification</CardTitle>
              <CardDescription>
                Analyze the image for watermark presence and validity
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <Button
                onClick={handleVerifyWatermark}
                disabled={!canProcess}
                className="w-full"
                size="lg"
              >
                {isProcessing ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    Analyzing Image...
                  </>
                ) : (
                  <>
                    <Search className="mr-2 h-4 w-4" />
                    Verify Watermark
                  </>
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
          {verificationResult && (
            <>
              {/* Status overview */}
              <Card>
                <CardHeader>
                  <div className="flex items-center space-x-2">
                    {getStatusIcon()}
                    <CardTitle>Verification Result</CardTitle>
                  </div>
                  <CardDescription>
                    {getStatusMessage()}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <div className="space-y-4">
                    <div className="grid grid-cols-2 gap-4 text-sm">
                      <div>
                        <span className="font-medium">Watermark Present:</span>
                        <div className={`mt-1 ${verificationResult.present ? 'text-green-600' : 'text-red-600'}`}>
                          {verificationResult.present ? 'Yes' : 'No'}
                        </div>
                      </div>
                      
                      {verificationResult.present && (
                        <>
                          <div>
                            <span className="font-medium">Signature Valid:</span>
                            <div className={`mt-1 ${verificationResult.signature_valid ? 'text-green-600' : 'text-red-600'}`}>
                              {verificationResult.signature_valid ? 'Yes' : 'No'}
                            </div>
                          </div>
                          
                          <div>
                            <span className="font-medium">Algorithm:</span>
                            <div className="mt-1 text-muted-foreground">
                              {verificationResult.algo_version || 'Unknown'}
                            </div>
                          </div>
                          
                          <div>
                            <span className="font-medium">Scheme:</span>
                            <div className="mt-1 text-muted-foreground">
                              {verificationResult.scheme || 'Unknown'}
                            </div>
                          </div>
                          
                          {verificationResult.bit_error_rate !== undefined && (
                            <div>
                              <span className="font-medium">Bit Error Rate:</span>
                              <div className={`mt-1 ${getBitErrorRateColor(verificationResult.bit_error_rate)}`}>
                                {(verificationResult.bit_error_rate * 100).toFixed(2)}%
                              </div>
                            </div>
                          )}
                        </>
                      )}
                    </div>
                  </div>
                </CardContent>
              </Card>

              {/* Payload details */}
              {verificationResult.present && verificationResult.payload_fields && (
                <Card>
                  <CardHeader>
                    <div className="flex items-center space-x-2">
                      <Info className="h-5 w-5 text-blue-500" />
                      <CardTitle>Payload Details</CardTitle>
                    </div>
                    <CardDescription>
                      Extracted watermark metadata
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-3 text-sm">
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Version:</span>
                        <span className="col-span-2">{verificationResult.payload_fields.ver}</span>
                      </div>
                      
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Tenant ID:</span>
                        <span className="col-span-2">{verificationResult.payload_fields.tenant_id}</span>
                      </div>
                      
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Template ID:</span>
                        <span className="col-span-2">{verificationResult.payload_fields.template_id}</span>
                      </div>
                      
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Issued At:</span>
                        <span className="col-span-2">{formatTimestamp(verificationResult.payload_fields.issued_at)}</span>
                      </div>
                      
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Nonce:</span>
                        <span className="col-span-2 font-mono text-xs">{verificationResult.payload_fields.nonce}</span>
                      </div>
                      
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Asset Digest:</span>
                        <span className="col-span-2 font-mono text-xs break-all">{verificationResult.payload_fields.asset_digest}</span>
                      </div>
                      
                      <div className="grid grid-cols-3 gap-4">
                        <span className="font-medium">Policy Hash:</span>
                        <span className="col-span-2 font-mono text-xs break-all">{verificationResult.payload_fields.policy_hash}</span>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              )}

              {/* Raw payload */}
              {verificationResult.present && verificationResult.payload_b64 && (
                <Card>
                  <CardHeader>
                    <CardTitle>Raw Payload</CardTitle>
                    <CardDescription>
                      Base64-encoded watermark payload
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <div className="p-3 bg-muted rounded-lg">
                      <code className="text-xs break-all text-muted-foreground">
                        {verificationResult.payload_b64}
                      </code>
                    </div>
                  </CardContent>
                </Card>
              )}

              {/* Quality assessment */}
              {verificationResult.present && verificationResult.bit_error_rate !== undefined && (
                <Card>
                  <CardHeader>
                    <CardTitle>Quality Assessment</CardTitle>
                    <CardDescription>
                      Watermark extraction quality metrics
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-3">
                      <div className="flex justify-between items-center">
                        <span className="text-sm font-medium">Bit Error Rate:</span>
                        <span className={`text-sm ${getBitErrorRateColor(verificationResult.bit_error_rate)}`}>
                          {(verificationResult.bit_error_rate * 100).toFixed(2)}%
                        </span>
                      </div>
                      
                      <div className="w-full bg-muted rounded-full h-2">
                        <div 
                          className={`h-2 rounded-full ${
                            verificationResult.bit_error_rate <= 0.02 ? 'bg-green-500' :
                            verificationResult.bit_error_rate <= 0.05 ? 'bg-yellow-500' : 'bg-red-500'
                          }`}
                          style={{ width: `${Math.min(verificationResult.bit_error_rate * 100 / 10 * 100, 100)}%` }}
                        />
                      </div>
                      
                      <div className="text-xs text-muted-foreground">
                        {verificationResult.bit_error_rate <= 0.02 && (
                          <span className="text-green-600">Excellent quality - watermark is clearly detectable</span>
                        )}
                        {verificationResult.bit_error_rate > 0.02 && verificationResult.bit_error_rate <= 0.05 && (
                          <span className="text-yellow-600">Good quality - watermark is detectable with some noise</span>
                        )}
                        {verificationResult.bit_error_rate > 0.05 && (
                          <span className="text-red-600">Poor quality - watermark may be degraded or corrupted</span>
                        )}
                      </div>
                    </div>
                  </CardContent>
                </Card>
              )}
            </>
          )}

          {!verificationResult && !isProcessing && (
            <Card className="border-dashed">
              <CardContent className="flex flex-col items-center justify-center py-12 text-center">
                <div className="text-muted-foreground">
                  <div className="text-lg mb-2">Ready to Verify</div>
                  <p className="text-sm">
                    Upload an image to check for embedded watermarks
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
