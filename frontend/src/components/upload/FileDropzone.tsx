import { useCallback, useState } from 'react';
import { useDropzone } from 'react-dropzone';
import { Upload, File, X, AlertCircle } from 'lucide-react';
import { cn, formatFileSize, isValidImageFile } from '../../lib/utils';
import { Button } from '../ui/Button';
import { Card, CardContent } from '../ui/Card';
import type { UploadConstraints } from '../../lib/types';

interface FileDropzoneProps {
  onFileSelect: (file: File) => void;
  onFileRemove?: () => void;
  currentFile?: File;
  disabled?: boolean;
  constraints?: UploadConstraints;
  className?: string;
  description?: string;
}

const defaultConstraints: UploadConstraints = {
  maxFileMB: 10,
  maxDimPx: 8000,
  supportedFormats: ['image/jpeg', 'image/png'],
};

export const FileDropzone: React.FC<FileDropzoneProps> = ({
  onFileSelect,
  onFileRemove,
  currentFile,
  disabled = false,
  constraints = defaultConstraints,
  className,
  description = "Drop your image here, or click to select"
}) => {
  const [error, setError] = useState<string | null>(null);

  const validateFile = useCallback((file: File): string | null => {
    // Check file type
    if (!isValidImageFile(file, constraints.supportedFormats)) {
      return `Unsupported file type. Please upload: ${constraints.supportedFormats.join(', ')}`;
    }

    // Check file size
    const maxBytes = constraints.maxFileMB * 1024 * 1024;
    if (file.size > maxBytes) {
      return `File too large. Maximum size: ${formatFileSize(maxBytes)}`;
    }

    return null;
  }, [constraints]);

  const onDrop = useCallback((acceptedFiles: File[], rejectedFiles: any[]) => {
    setError(null);

    if (rejectedFiles.length > 0) {
      setError('File rejected. Please check file type and size.');
      return;
    }

    if (acceptedFiles.length === 0) {
      return;
    }

    const file = acceptedFiles[0];
    const validationError = validateFile(file);
    
    if (validationError) {
      setError(validationError);
      return;
    }

    onFileSelect(file);
  }, [onFileSelect, validateFile]);

  const { getRootProps, getInputProps, isDragActive } = useDropzone({
    onDrop,
    accept: {
      'image/jpeg': ['.jpg', '.jpeg'],
      'image/png': ['.png'],
    },
    maxFiles: 1,
    disabled,
  });

  const handleRemoveFile = () => {
    setError(null);
    onFileRemove?.();
  };

  return (
    <Card className={cn("w-full shadow-lg hover:shadow-xl transition-all", className)}>
      <CardContent className="p-6">
        {currentFile ? (
          // File selected state
          <div className="space-y-4">
            <div className="flex items-center justify-between p-4 bg-muted rounded-lg">
              <div className="flex items-center space-x-3">
                <File className="h-8 w-8 text-primary" />
                <div>
                  <p className="font-medium">{currentFile.name}</p>
                  <p className="text-sm text-muted-foreground">
                    {formatFileSize(currentFile.size)} • {currentFile.type}
                  </p>
                </div>
              </div>
              {onFileRemove && (
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={handleRemoveFile}
                  disabled={disabled}
                  className="h-8 w-8"
                >
                  <X className="h-4 w-4" />
                </Button>
              )}
            </div>
            
            {/* File preview */}
            <div className="relative max-w-md mx-auto">
              <img
                src={URL.createObjectURL(currentFile)}
                alt="Preview"
                className="max-w-full h-auto max-h-64 rounded-lg border"
                onLoad={() => URL.revokeObjectURL(URL.createObjectURL(currentFile))}
              />
            </div>
          </div>
        ) : (
          // Dropzone state
                      <div
              {...getRootProps()}
              className={cn(
                "relative cursor-pointer rounded-lg border-2 border-dashed p-8 text-center transition-all",
                isDragActive ? "border-blue-500 bg-gradient-to-br from-blue-50 to-blue-100 shadow-lg" : "border-gray-300 hover:border-blue-400",
                disabled && "cursor-not-allowed opacity-50",
                className
              )}
            >
            <input {...getInputProps()} />
            <div className="mx-auto flex max-w-[420px] flex-col items-center justify-center text-center">
              <Upload className={cn(
                "mx-auto h-12 w-12 mb-4",
                isDragActive ? "text-blue-600" : "text-gray-500"
              )} />
              
              <h3 className="text-lg font-semibold">
                {isDragActive ? "Drop your image here" : "Upload Image"}
              </h3>
              
              <p className="text-sm text-gray-600 mt-2">
                {description}
              </p>
              
              <div className="mt-4 text-xs text-gray-500 space-y-1">
                <p>Supported formats: JPEG, PNG</p>
                <p>Maximum size: {formatFileSize(constraints.maxFileMB * 1024 * 1024)}</p>
                <p>Maximum dimensions: {constraints.maxDimPx}px</p>
              </div>
            </div>
          </div>
        )}

        {error && (
          <div className="mt-4 flex items-center space-x-2 text-red-600">
            <AlertCircle className="h-4 w-4" />
            <p className="text-sm">{error}</p>
          </div>
        )}
      </CardContent>
    </Card>
  );
};
