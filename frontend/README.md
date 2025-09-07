# ClankerTrap Frontend

Modern React TypeScript frontend for the ClankerTrap watermarking system.

## Features

- **Issue Tab**: Upload images and embed watermarks with template selection
- **Verify Tab**: Upload images to detect and analyze embedded watermarks  
- **Templates Tab**: Browse available watermark templates
- Drag & drop file upload with preview
- Real-time backend integration
- Responsive design for desktop and mobile
- Comprehensive error handling and loading states

## Quick Start

### Development
```bash
npm install
npm run dev
```
Opens at http://localhost:3000 with proxy to backend on :8080

### Production Build
```bash
npm run build
npm run preview
```

## Project Structure

```
src/
├── components/          # Reusable UI components
│   ├── ui/             # Base UI components (Button, Card, Tabs)
│   ├── layout/         # Layout components  
│   ├── upload/         # File upload components
│   └── watermark/      # Watermark-specific components
├── pages/              # Main application pages
│   ├── Issue.tsx       # Watermark issuance
│   ├── Verify.tsx      # Watermark verification
│   └── Templates.tsx   # Template browser
├── lib/                # Core utilities
│   ├── api.ts          # Backend API client
│   ├── types.ts        # TypeScript definitions
│   └── utils.ts        # Helper functions
└── hooks/              # Custom React hooks
```

## Configuration

Environment variables in `.env`:

```bash
# Backend API endpoint
VITE_API_BASE_URL=http://localhost:8080

# File upload limits  
VITE_MAX_FILE_SIZE=10
VITE_MAX_DIM_PX=8000

# Feature flags
VITE_ENABLE_DEBUG=true
VITE_ENABLE_TRACING=true
```

## API Integration

The frontend integrates with the ClankerTrap Go backend:

- `GET /api/v1/templates` - List available templates
- `POST /api/v1/watermark` - Issue watermark (with idempotency)
- `POST /api/v1/extract` - Verify/extract watermark
- `GET /healthz` - Health check
- `GET /readyz` - Readiness check

## UI Components

Built with:
- **React 18+** with TypeScript
- **TailwindCSS** for styling
- **Radix UI** for accessible components
- **Lucide React** for icons
- **React Dropzone** for file uploads
- **Axios** for HTTP requests

## Development

### Running Tests
```bash
npm test
```

### Linting
```bash
npm run lint
```

### Type Checking
```bash
npx tsc --noEmit
```

## Building for Production

The build creates optimized static files in `dist/`:

```bash
npm run build
```

Files are code-split and optimized:
- Vendor bundle (React, etc.)
- UI components bundle  
- Utilities bundle (axios, etc.)
- Main application bundle

## Browser Support

- Modern browsers (Chrome 90+, Firefox 88+, Safari 14+)
- Mobile responsive design
- Accessibility features (ARIA labels, keyboard navigation)

## Architecture

The frontend follows modern React patterns:

- **Functional components** with hooks
- **TypeScript** for type safety
- **Component composition** over inheritance
- **Custom hooks** for reusable logic
- **Error boundaries** for graceful failures
- **Loading states** for better UX

## Troubleshooting

### Backend Connection Issues
1. Ensure backend is running on port 8080
2. Check CORS settings if accessing from different domain
3. Verify `/healthz` endpoint responds

### Build Issues
1. Clear node_modules and reinstall: `rm -rf node_modules package-lock.json && npm install`
2. Check Node.js version compatibility
3. Verify all TypeScript errors are resolved

### Upload Issues
1. Check file size limits (default 10MB)
2. Verify supported formats (JPEG, PNG)
3. Check browser file API support