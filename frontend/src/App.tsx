import { useState, useEffect } from 'react';
import { Card, CardContent } from './components/ui/Card';
import { Button } from './components/ui/Button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from './components/ui/Tabs';
import { Badge } from './components/ui/Badge';
import { Issue } from './pages/Issue';
import { Verify } from './pages/Verify';
import { Templates } from './pages/Templates';
import type { Template, TabType } from './lib/types';
import { clankerTrapApi } from './lib/api';
import { 
  AlertCircle, 
  CheckCircle, 
  Loader2, 
  Shield, 
  Eye, 
  Settings,
  Hash,
  Clock,
  Activity
} from 'lucide-react';

function App() {
  const [activeTab, setActiveTab] = useState<TabType>('issue');
  const [templates, setTemplates] = useState<Template[]>([]);
  const [isLoadingTemplates, setIsLoadingTemplates] = useState(false);
  const [templatesError, setTemplatesError] = useState<string | null>(null);
  const [healthStatus, setHealthStatus] = useState<'loading' | 'healthy' | 'error'>('loading');

  // Check health on mount
  useEffect(() => {
    const checkHealth = async () => {
      try {
        await clankerTrapApi.checkReadiness();
        setHealthStatus('healthy');
      } catch (error) {
        console.error('Health check failed:', error);
        setHealthStatus('error');
      }
    };

    checkHealth();
  }, []);

  // Load templates
  const loadTemplates = async () => {
    setIsLoadingTemplates(true);
    setTemplatesError(null);
    
    try {
      const fetchedTemplates = await clankerTrapApi.getTemplates();
      setTemplates(fetchedTemplates);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to load templates';
      setTemplatesError(errorMessage);
      console.error('Failed to load templates:', error);
    } finally {
      setIsLoadingTemplates(false);
    }
  };

  // Load templates on mount
  useEffect(() => {
    loadTemplates();
  }, []);

  const handleTabChange = (value: string) => {
    setActiveTab(value as TabType);
  };

  if (healthStatus === 'loading') {
    return (
      <div className="min-h-screen bg-gradient-to-br from-blue-50 to-slate-100 flex items-center justify-center p-4">
        <Card className="w-full max-w-md shadow-xl">
          <CardContent className="flex flex-col items-center justify-center py-12">
            <div className="relative mb-6">
              <div className="h-16 w-16 bg-gradient-to-br from-blue-500 to-cyan-600 rounded-2xl flex items-center justify-center shadow-lg">
                <Shield className="h-8 w-8 text-white" />
              </div>
              <div className="absolute -inset-2 bg-gradient-to-r from-blue-500 to-cyan-600 rounded-2xl blur opacity-20 animate-pulse" />
            </div>
            <Loader2 className="h-8 w-8 animate-spin mb-4 text-blue-600" />
            <h2 className="text-xl font-bold mb-2 text-gray-900">
              Connecting to ClankerTrap
            </h2>
            <p className="text-sm text-gray-600 text-center">
              Checking backend health and readiness...
            </p>
          </CardContent>
        </Card>
      </div>
    );
  }

  if (healthStatus === 'error') {
    return (
      <div className="min-h-screen bg-gradient-to-br from-red-50 to-slate-100 flex items-center justify-center p-4">
        <Card className="w-full max-w-md shadow-xl border-red-200">
          <CardContent className="flex flex-col items-center justify-center py-12">
            <div className="relative mb-6">
              <div className="h-16 w-16 bg-gradient-to-br from-red-500 to-orange-600 rounded-2xl flex items-center justify-center shadow-lg">
                <AlertCircle className="h-8 w-8 text-white" />
              </div>
              <div className="absolute -inset-2 bg-gradient-to-r from-red-500 to-orange-600 rounded-2xl blur opacity-20 animate-pulse" />
            </div>
            <h2 className="text-xl font-bold mb-2 text-red-900">Connection Failed</h2>
            <p className="text-sm text-gray-600 text-center mb-6">
              Unable to connect to the ClankerTrap backend. Please check that the server is running.
            </p>
            <Button
              onClick={() => window.location.reload()}
              className="bg-gradient-to-r from-red-600 to-red-700 text-white shadow-lg hover:shadow-xl transition-all"
            >
              Retry Connection
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-blue-50/30 to-slate-100">
      {/* Modern Header */}
      <header className="relative border-b border-gray-200 overflow-hidden">
        {/* Background */}
        <div className="absolute inset-0 bg-gradient-to-r from-slate-900 via-blue-900 to-slate-900" />
        <div className="absolute inset-0 opacity-5">
          <div className="absolute inset-0" style={{
            backgroundImage: `url("data:image/svg+xml,%3Csvg width='60' height='60' viewBox='0 0 60 60' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='none' fill-rule='evenodd'%3E%3Cg fill='%23ffffff' fill-opacity='0.4'%3E%3Ccircle cx='30' cy='30' r='1'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E")`,
            backgroundSize: '30px 30px'
          }} />
        </div>
        
        <div className="container mx-auto px-4 py-6 relative">
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-4">
              {/* Logo */}
              <div className="relative">
                <div className="h-12 w-12 bg-gradient-to-br from-cyan-400 to-blue-600 rounded-2xl flex items-center justify-center shadow-2xl">
                  <Shield className="h-7 w-7 text-white" />
                </div>
                <div className="absolute -inset-1 bg-gradient-to-r from-cyan-400 to-blue-600 rounded-2xl blur opacity-25 animate-pulse" />
              </div>
              
              <div>
                <div className="flex items-center space-x-3">
                  <h1 className="text-3xl font-bold text-white">
                    ClankerTrap
                  </h1>
                  <div className="flex items-center space-x-1">
                    <div className="h-2 w-2 bg-green-400 rounded-full animate-pulse" />
                    <span className="text-xs text-green-400 font-semibold tracking-wide">ONLINE</span>
                  </div>
                </div>
                <p className="text-sm text-slate-300 font-mono mt-1">
                  Self-hosted Detection • DCT-QIM Watermarking • Ed25519 Signatures
                </p>
              </div>
            </div>
            
            <div className="flex items-center space-x-4">
              {/* System Status */}
              <div className="hidden md:flex items-center space-x-3 bg-white/10 backdrop-blur-sm px-4 py-3 rounded-xl border border-white/20">
                <div className="text-xs">
                  <div className="text-slate-400 mb-1">Tenant</div>
                  <div className="text-white font-mono text-sm">t_local</div>
                </div>
                <div className="w-px h-8 bg-slate-600" />
                <div className="text-xs">
                  <div className="text-slate-400 mb-1">Algorithm</div>
                  <div className="text-cyan-400 font-mono text-sm">dct_qim_v1</div>
                </div>
              </div>
              
              {/* Badges */}
              <div className="flex items-center space-x-2">
                <Badge variant="outline" className="text-xs bg-slate-800/50 border-slate-600 text-slate-300">
                  <Hash className="h-3 w-3 mr-1" />
                  POC v0.1
                </Badge>
                <Badge variant="outline" className="text-xs bg-blue-900/50 border-blue-600 text-blue-300">
                  <Activity className="h-3 w-3 mr-1" />
                  SQLite WAL
                </Badge>
              </div>
            </div>
          </div>
          
          {/* Status Bar */}
          <div className="mt-6 flex items-center justify-between text-xs">
            <div className="flex items-center space-x-6 text-slate-300">
              <span className="flex items-center space-x-2 bg-white/10 backdrop-blur-sm px-3 py-1.5 rounded-lg">
                <CheckCircle className="h-3 w-3 text-green-400" />
                <span>Health: OK</span>
              </span>
              <span className="flex items-center space-x-2 bg-white/10 backdrop-blur-sm px-3 py-1.5 rounded-lg">
                <CheckCircle className="h-3 w-3 text-green-400" />
                <span>Readiness: OK</span>
              </span>
              <span className="flex items-center space-x-2 bg-white/10 backdrop-blur-sm px-3 py-1.5 rounded-lg">
                <Clock className="h-3 w-3 text-blue-400" />
                <span>Uptime: 2h 34m</span>
              </span>
            </div>
            <div className="flex items-center space-x-4 text-slate-400">
              <span className="bg-white/10 backdrop-blur-sm px-3 py-1.5 rounded-lg">Max file: 10MB</span>
              <span className="bg-white/10 backdrop-blur-sm px-3 py-1.5 rounded-lg">Max dim: 8000px</span>
              <span className="flex items-center space-x-2 bg-white/10 backdrop-blur-sm px-3 py-1.5 rounded-lg">
                <div className="h-2 w-2 bg-cyan-400 rounded-full animate-pulse" />
                <span className="font-mono">:8080</span>
              </span>
            </div>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="container mx-auto px-4 py-8">
        <Tabs value={activeTab} onValueChange={handleTabChange} className="space-y-8">
          {/* Tab Navigation */}
          <div className="flex justify-center">
            <TabsList className="grid w-full max-w-md grid-cols-3 shadow-lg">
              <TabsTrigger value="issue" className="flex items-center space-x-2">
                <Shield className="h-4 w-4" />
                <span className="font-medium">Issue</span>
              </TabsTrigger>
              <TabsTrigger value="verify" className="flex items-center space-x-2">
                <Eye className="h-4 w-4" />
                <span className="font-medium">Verify</span>
              </TabsTrigger>
              <TabsTrigger value="templates" className="flex items-center space-x-2">
                <Settings className="h-4 w-4" />
                <span className="font-medium">Templates</span>
              </TabsTrigger>
            </TabsList>
          </div>

          <TabsContent value="issue" className="animate-fade-in">
            <Issue 
              templates={templates}
              onLoadTemplates={loadTemplates}
            />
          </TabsContent>
          
          <TabsContent value="verify" className="animate-fade-in">
            <Verify />
          </TabsContent>
          
          <TabsContent value="templates" className="animate-fade-in">
            <Templates 
              templates={templates}
              isLoading={isLoadingTemplates}
              onRefresh={loadTemplates}
            />
          </TabsContent>
        </Tabs>

        {/* Error Display */}
        {templatesError && (
          <Card className="mt-8 border-red-200 bg-red-50 animate-slide-up">
            <CardContent className="p-6">
              <div className="flex items-center space-x-3 text-red-700">
                <AlertCircle className="h-5 w-5 flex-shrink-0" />
                <div>
                  <p className="font-semibold">Templates Error</p>
                  <p className="text-sm text-red-600 mt-1">{templatesError}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        )}
      </main>

      {/* Footer */}
      <footer className="border-t border-gray-200 bg-white/50 backdrop-blur-sm mt-16">
        <div className="container mx-auto px-4 py-8">
          <div className="flex flex-col sm:flex-row items-center justify-between text-sm text-gray-600">
            <div className="flex items-center space-x-4 mb-4 sm:mb-0">
              <span className="font-semibold">© 2024 ClankerTrap</span>
              <div className="w-px h-4 bg-gray-300" />
              <span>Watermark Detection System</span>
            </div>
            
            <div className="flex items-center space-x-6">
              <a
                href="/api/v1/templates"
                target="_blank"
                rel="noopener noreferrer"
                className="hover:text-blue-600 transition-colors font-medium"
              >
                API
              </a>
              <a
                href="/healthz"
                target="_blank"
                rel="noopener noreferrer"
                className="hover:text-green-600 transition-colors font-medium"
              >
                Health
              </a>
              <Badge variant="outline" className="text-xs">
                POC v0.1
              </Badge>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}

export default App;