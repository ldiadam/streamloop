'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { 
  CreditCard, 
  Plus, 
  Edit, 
  Trash2, 
  ArrowLeft,
  DollarSign,
  Calendar,
  Users,
  CheckCircle,
  XCircle
} from 'lucide-react';
import { api } from '@/lib/api';

interface SubscriptionPlan {
  id: number;
  name: string;
  description: string;
  price: number;
  duration: number;
  features: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

interface Subscription {
  id: number;
  user_id: number;
  plan_id: number;
  status: string;
  start_date: string;
  end_date: string;
  created_at: string;
  updated_at: string;
}

interface CreatePlanData {
  name: string;
  description: string;
  price: number;
  duration: number;
  features: string;
}

interface UpdatePlanData {
  name: string;
  description: string;
  price: number;
  duration: number;
  features: string;
  is_active: boolean;
}

export default function AdminSubscriptions() {
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [subscriptions, setSubscriptions] = useState<Subscription[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState('');
  const [isCreatePlanDialogOpen, setIsCreatePlanDialogOpen] = useState(false);
  const [isEditPlanDialogOpen, setIsEditPlanDialogOpen] = useState(false);
  const [selectedPlan, setSelectedPlan] = useState<SubscriptionPlan | null>(null);
  const [createPlanData, setCreatePlanData] = useState<CreatePlanData>({
    name: '',
    description: '',
    price: 0,
    duration: 1,
    features: ''
  });
  const [updatePlanData, setUpdatePlanData] = useState<UpdatePlanData>({
    name: '',
    description: '',
    price: 0,
    duration: 1,
    features: '',
    is_active: true
  });
  const router = useRouter();

  useEffect(() => {
    // Check admin authentication
    const token = localStorage.getItem('admin_token');
    if (!token) {
      router.push('/admin/login');
      return;
    }
    
    api.defaults.headers.common['Authorization'] = `Bearer ${token}`;
    fetchData();
  }, [router]);

  const fetchData = async () => {
    try {
      const [plansResponse, subscriptionsResponse] = await Promise.all([
        api.get('/admin/subscription-plans'),
        api.get('/admin/subscriptions?limit=100&offset=0')
      ]);
      
      if (plansResponse.data.success) {
        setPlans(plansResponse.data.data || []);
      }
      
      if (subscriptionsResponse.data.success) {
        setSubscriptions(subscriptionsResponse.data.data || []);
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to load data');
    } finally {
      setIsLoading(false);
    }
  };

  const handleCreatePlan = async () => {
    try {
      const response = await api.post('/admin/subscription-plans', createPlanData);
      if (response.data.success) {
        setPlans([response.data.data, ...plans]);
        setIsCreatePlanDialogOpen(false);
        setCreatePlanData({ name: '', description: '', price: 0, duration: 1, features: '' });
      } else {
        setError(response.data.error || 'Failed to create plan');
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to create plan');
    }
  };

  const handleUpdatePlan = async () => {
    if (!selectedPlan) return;
    
    try {
      const response = await api.put(`/admin/subscription-plans/${selectedPlan.id}`, updatePlanData);
      if (response.data.success) {
        setPlans((plans || []).map(plan => 
          plan.id === selectedPlan.id ? response.data.data : plan
        ));
        setIsEditPlanDialogOpen(false);
        setSelectedPlan(null);
      } else {
        setError(response.data.error || 'Failed to update plan');
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to update plan');
    }
  };

  const handleDeletePlan = async (planId: number) => {
    if (!confirm('Are you sure you want to delete this subscription plan?')) return;
    
    try {
      const response = await api.delete(`/admin/subscription-plans/${planId}`);
      if (response.data.success) {
        setPlans((plans || []).filter(plan => plan.id !== planId));
      } else {
        setError(response.data.error || 'Failed to delete plan');
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to delete plan');
    }
  };

  const handleCancelSubscription = async (subscriptionId: number) => {
    if (!confirm('Are you sure you want to cancel this subscription?')) return;
    
    try {
      const response = await api.put(`/admin/subscriptions/${subscriptionId}/cancel`);
      if (response.data.success) {
        setSubscriptions((subscriptions || []).map(sub => 
          sub.id === subscriptionId ? { ...sub, status: 'cancelled' } : sub
        ));
      } else {
        setError(response.data.error || 'Failed to cancel subscription');
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to cancel subscription');
    }
  };

  const openEditPlanDialog = (plan: SubscriptionPlan) => {
    setSelectedPlan(plan);
    setUpdatePlanData({
      name: plan.name,
      description: plan.description,
      price: plan.price,
      duration: plan.duration,
      features: plan.features,
      is_active: plan.is_active
    });
    setIsEditPlanDialogOpen(true);
  };

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center py-4">
            <div className="flex items-center">
              <Button variant="ghost" size="sm" onClick={() => router.push('/admin/dashboard')}>
                <ArrowLeft className="h-4 w-4 mr-2" />
                Back to Dashboard
              </Button>
              <div className="ml-4 flex items-center">
                <CreditCard className="h-6 w-6 text-blue-600 mr-2" />
                <h1 className="text-2xl font-bold text-gray-900">Subscription Management</h1>
              </div>
            </div>
          </div>
        </div>
      </header>

      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {error && (
          <Alert variant="destructive" className="mb-6">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        <Tabs defaultValue="plans" className="space-y-6">
          <TabsList>
            <TabsTrigger value="plans">Subscription Plans</TabsTrigger>
            <TabsTrigger value="subscriptions">Active Subscriptions</TabsTrigger>
          </TabsList>

          <TabsContent value="plans">
            {/* Plans Management */}
            <div className="flex justify-between items-center mb-6">
              <h2 className="text-xl font-semibold">Subscription Plans</h2>
              
              <Dialog open={isCreatePlanDialogOpen} onOpenChange={setIsCreatePlanDialogOpen}>
                <DialogTrigger asChild>
                  <Button>
                    <Plus className="h-4 w-4 mr-2" />
                    Add Plan
                  </Button>
                </DialogTrigger>
                <DialogContent className="max-w-md">
                  <DialogHeader>
                    <DialogTitle>Create Subscription Plan</DialogTitle>
                    <DialogDescription>
                      Add a new subscription plan
                    </DialogDescription>
                  </DialogHeader>
                  <div className="space-y-4">
                    <div>
                      <Label htmlFor="name">Plan Name</Label>
                      <Input
                        id="name"
                        value={createPlanData.name}
                        onChange={(e) => setCreatePlanData({...createPlanData, name: e.target.value})}
                        placeholder="e.g., Basic, Pro, Enterprise"
                      />
                    </div>
                    <div>
                      <Label htmlFor="description">Description</Label>
                      <Textarea
                        id="description"
                        value={createPlanData.description}
                        onChange={(e) => setCreatePlanData({...createPlanData, description: e.target.value})}
                        placeholder="Plan description"
                      />
                    </div>
                    <div>
                      <Label htmlFor="price">Price (IDR)</Label>
                      <Input
                        id="price"
                        type="number"
                        step="1000"
                        value={createPlanData.price}
                        onChange={(e) => setCreatePlanData({...createPlanData, price: parseFloat(e.target.value) || 0})}
                        placeholder="50000"
                      />
                    </div>
                    <div>
                      <Label htmlFor="duration">Duration (months)</Label>
                      <Input
                        id="duration"
                        type="number"
                        value={createPlanData.duration}
                        onChange={(e) => setCreatePlanData({...createPlanData, duration: parseInt(e.target.value) || 1})}
                        placeholder="1"
                      />
                    </div>
                    <div>
                      <Label htmlFor="features">Features</Label>
                      <Textarea
                        id="features"
                        value={createPlanData.features}
                        onChange={(e) => setCreatePlanData({...createPlanData, features: e.target.value})}
                        placeholder="List of features (comma-separated)"
                      />
                    </div>
                  </div>
                  <DialogFooter>
                    <Button variant="outline" onClick={() => setIsCreatePlanDialogOpen(false)}>Cancel</Button>
                    <Button onClick={handleCreatePlan}>Create Plan</Button>
                  </DialogFooter>
                </DialogContent>
              </Dialog>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {(plans || []).map((plan) => (
                <Card key={plan.id} className={`${!plan.is_active ? 'opacity-60' : ''}`}>
                  <CardHeader>
                    <div className="flex justify-between items-start">
                      <div>
                        <CardTitle className="flex items-center">
                          {plan.name}
                          <Badge variant={plan.is_active ? 'default' : 'secondary'} className="ml-2">
                            {plan.is_active ? 'Active' : 'Inactive'}
                          </Badge>
                        </CardTitle>
                        <CardDescription>{plan.description}</CardDescription>
                      </div>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-4">
                      <div className="flex items-center justify-between">
                        <span className="text-2xl font-bold">${plan.price}</span>
                        <span className="text-sm text-gray-500">/{plan.duration} month{plan.duration > 1 ? 's' : ''}</span>
                      </div>
                      
                      <div>
                        <h4 className="font-medium mb-2">Features:</h4>
                        <p className="text-sm text-gray-600">{plan.features}</p>
                      </div>
                      
                      <div className="flex space-x-2">
                        <Button variant="outline" size="sm" onClick={() => openEditPlanDialog(plan)}>
                          <Edit className="h-4 w-4 mr-1" />
                          Edit
                        </Button>
                        <Button variant="outline" size="sm" onClick={() => handleDeletePlan(plan.id)}>
                          <Trash2 className="h-4 w-4 mr-1" />
                          Delete
                        </Button>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          </TabsContent>

          <TabsContent value="subscriptions">
            {/* Active Subscriptions */}
            <Card>
              <CardHeader>
                <CardTitle>Active Subscriptions ({subscriptions?.length || 0})</CardTitle>
                <CardDescription>
                  Manage user subscriptions
                </CardDescription>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full">
                    <thead>
                      <tr className="border-b">
                        <th className="text-left py-3 px-4 font-medium">User ID</th>
                        <th className="text-left py-3 px-4 font-medium">Plan ID</th>
                        <th className="text-left py-3 px-4 font-medium">Status</th>
                        <th className="text-left py-3 px-4 font-medium">Start Date</th>
                        <th className="text-left py-3 px-4 font-medium">End Date</th>
                        <th className="text-right py-3 px-4 font-medium">Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      {(subscriptions || []).map((subscription) => (
                        <tr key={subscription.id} className="border-b hover:bg-gray-50">
                          <td className="py-3 px-4">{subscription.user_id}</td>
                          <td className="py-3 px-4">{subscription.plan_id}</td>
                          <td className="py-3 px-4">
                            <Badge variant={subscription.status === 'active' ? 'default' : 'destructive'}>
                              {subscription.status === 'active' ? (
                                <><CheckCircle className="h-3 w-3 mr-1" />Active</>
                              ) : (
                                <><XCircle className="h-3 w-3 mr-1" />Cancelled</>
                              )}
                            </Badge>
                          </td>
                          <td className="py-3 px-4 text-sm">
                            {new Date(subscription.start_date).toLocaleDateString()}
                          </td>
                          <td className="py-3 px-4 text-sm">
                            {new Date(subscription.end_date).toLocaleDateString()}
                          </td>
                          <td className="py-3 px-4 text-right">
                            {subscription.status === 'active' && (
                              <Button 
                                variant="outline" 
                                size="sm" 
                                onClick={() => handleCancelSubscription(subscription.id)}
                              >
                                Cancel
                              </Button>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>

        {/* Edit Plan Dialog */}
        <Dialog open={isEditPlanDialogOpen} onOpenChange={setIsEditPlanDialogOpen}>
          <DialogContent className="max-w-md">
            <DialogHeader>
              <DialogTitle>Edit Subscription Plan</DialogTitle>
              <DialogDescription>
                Update plan information
              </DialogDescription>
            </DialogHeader>
            <div className="space-y-4">
              <div>
                <Label htmlFor="edit-name">Plan Name</Label>
                <Input
                  id="edit-name"
                  value={updatePlanData.name}
                  onChange={(e) => setUpdatePlanData({...updatePlanData, name: e.target.value})}
                />
              </div>
              <div>
                <Label htmlFor="edit-description">Description</Label>
                <Textarea
                  id="edit-description"
                  value={updatePlanData.description}
                  onChange={(e) => setUpdatePlanData({...updatePlanData, description: e.target.value})}
                />
              </div>
              <div>
                <Label htmlFor="edit-price">Price (IDR)</Label>
                <Input
                  id="edit-price"
                  type="number"
                  step="1000"
                  value={updatePlanData.price}
                  onChange={(e) => setUpdatePlanData({...updatePlanData, price: parseFloat(e.target.value) || 0})}
                />
              </div>
              <div>
                <Label htmlFor="edit-duration">Duration (months)</Label>
                <Input
                  id="edit-duration"
                  type="number"
                  value={updatePlanData.duration}
                  onChange={(e) => setUpdatePlanData({...updatePlanData, duration: parseInt(e.target.value) || 1})}
                />
              </div>
              <div>
                <Label htmlFor="edit-features">Features</Label>
                <Textarea
                  id="edit-features"
                  value={updatePlanData.features}
                  onChange={(e) => setUpdatePlanData({...updatePlanData, features: e.target.value})}
                />
              </div>
              <div className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  id="edit-active"
                  checked={updatePlanData.is_active}
                  onChange={(e) => setUpdatePlanData({...updatePlanData, is_active: e.target.checked})}
                  className="rounded"
                />
                <Label htmlFor="edit-active">Active Plan</Label>
              </div>
            </div>
            <DialogFooter>
              <Button variant="outline" onClick={() => setIsEditPlanDialogOpen(false)}>Cancel</Button>
              <Button onClick={handleUpdatePlan}>Update Plan</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>
    </div>
  );
}