'use client';

import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Check, Crown, Zap } from 'lucide-react';
import TripayCheckout from '@/components/payment/TripayCheckout';
import { useRouter, useSearchParams } from 'next/navigation';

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
  popular?: boolean;
}

const getDefaultPlans = (): SubscriptionPlan[] => [
  {
    id: 1,
    name: 'Basic',
    description: 'Perfect for getting started with video streaming',
    price: 25000,
    duration: 1,
    features: '["Up to 5 videos", "720p streaming", "Basic analytics", "Email support"]',
    is_active: true,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString()
  },
  {
    id: 2,
    name: 'Pro',
    description: 'Advanced features for content creators',
    price: 250000,
    duration: 1,
    features: '["Unlimited videos", "1080p streaming", "Advanced analytics", "Priority support", "Custom branding"]',
    is_active: true,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    popular: true
  },
  {
    id: 3,
    name: 'Enterprise',
    description: 'Full-featured solution for businesses',
    price: 2500000,
    duration: 1,
    features: '["Unlimited everything", "4K streaming", "Real-time analytics", "24/7 support", "API access", "White-label solution"]',
    is_active: true,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString()
  }
];

export default function SubscriptionPage() {
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [selectedPlan, setSelectedPlan] = useState<SubscriptionPlan | null>(null);
  const [showCheckout, setShowCheckout] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const router = useRouter();
  const searchParams = useSearchParams();

  useEffect(() => {
    fetchPlans();
  }, []);

  useEffect(() => {
    // Auto-select plan if planId is provided in URL
    const planId = searchParams.get('planId');
    if (planId && plans.length > 0) {
      const plan = plans.find(p => p.id === parseInt(planId));
      if (plan) {
        setSelectedPlan(plan);
        setShowCheckout(true);
      }
    }
  }, [plans, searchParams]);

  const fetchPlans = async () => {
    try {
      const response = await fetch('http://localhost:8080/api/v1/subscription-plans', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        }
      });

      if (response.ok) {
        const result = await response.json();
        // Check if response has the expected structure
        if (result.success && Array.isArray(result.data)) {
          setPlans(result.data);
        } else {
          console.error('API response structure unexpected:', result);
          // Use fallback plans
          setPlans(getDefaultPlans());
        }
      } else {
        // Fallback to default plans if API fails
        setPlans(getDefaultPlans());
      }
    } catch (err) {
      setError('Failed to load subscription plans');
      // Ensure plans is always an array even on error
      setPlans(getDefaultPlans());
    } finally {
      setLoading(false);
    }
  };

  const handleSelectPlan = (plan: SubscriptionPlan) => {
    setSelectedPlan(plan);
    setShowCheckout(true);
  };

  const handlePaymentSuccess = () => {
    setShowCheckout(false);
    setSelectedPlan(null);
    router.push('/dashboard?subscription=success');
  };

  const handlePaymentError = (error: string) => {
    setError(error);
  };

  if (loading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center">Loading subscription plans...</div>
      </div>
    );
  }

  if (showCheckout && selectedPlan) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="mb-6">
          <Button 
            variant="outline" 
            onClick={() => setShowCheckout(false)}
          >
            ← Back to Plans
          </Button>
        </div>
        <TripayCheckout
          planId={selectedPlan.id}
          planName={selectedPlan.name}
          price={selectedPlan.price}
          onSuccess={handlePaymentSuccess}
          onError={handlePaymentError}
        />
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center mb-12">
        <h1 className="text-4xl font-bold mb-4">Choose Your Plan</h1>
        <p className="text-xl text-gray-600 max-w-2xl mx-auto">
          Unlock the full potential of StreamLoop with our flexible subscription plans
        </p>
      </div>

      {error && (
        <Alert variant="destructive" className="mb-6">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      <div className="grid md:grid-cols-3 gap-8 max-w-6xl mx-auto">
        {plans.map((plan) => (
          <Card 
            key={plan.id} 
            className={`relative ${plan.popular ? 'border-blue-500 shadow-lg scale-105' : ''}`}
          >
            {plan.popular && (
              <Badge className="absolute -top-3 left-1/2 transform -translate-x-1/2 bg-blue-500">
                <Crown className="h-3 w-3 mr-1" />
                Most Popular
              </Badge>
            )}
            
            <CardHeader className="text-center">
              <CardTitle className="text-2xl">{plan.name}</CardTitle>
              <CardDescription className="mb-2">
                {plan.description}
              </CardDescription>
              <CardDescription>
                <span className="text-3xl font-bold">Rp {plan.price.toLocaleString('id-ID')}</span>
                <span className="text-gray-500">/month</span>
              </CardDescription>
            </CardHeader>
            
            <CardContent className="space-y-4">
              <ul className="space-y-3">
                {JSON.parse(plan.features).map((feature: string, index: number) => (
                  <li key={index} className="flex items-center gap-2">
                    <Check className="h-4 w-4 text-green-500 flex-shrink-0" />
                    <span className="text-sm">{feature}</span>
                  </li>
                ))}
              </ul>
              
              <Button 
                onClick={() => handleSelectPlan(plan)}
                className={`w-full ${plan.popular ? 'bg-blue-500 hover:bg-blue-600' : ''}`}
                variant={plan.popular ? 'default' : 'outline'}
              >
                {plan.popular && <Zap className="h-4 w-4 mr-2" />}
                Get Started
              </Button>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="text-center mt-12">
        <p className="text-gray-600 mb-4">
          All plans include a 14-day free trial. Cancel anytime.
        </p>
        <p className="text-sm text-gray-500">
          Need a custom solution? <a href="/contact" className="text-blue-500 hover:underline">Contact us</a>
        </p>
      </div>
    </div>
  );
}