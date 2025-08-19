'use client';

import React, { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Loader2, CreditCard, CheckCircle } from 'lucide-react';

interface StripeCheckoutProps {
  planId: string;
  planName: string;
  price: number;
  onSuccess?: () => void;
  onError?: (error: string) => void;
}

export default function StripeCheckout({ planId, planName, price, onSuccess, onError }: StripeCheckoutProps) {
  const [loading, setLoading] = useState(false);
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState('');

  const handlePayment = async () => {
    setLoading(true);
    setError('');

    try {
      // Simulate payment processing
      await new Promise(resolve => setTimeout(resolve, 2000));
      
      // In a real implementation, you would:
      // 1. Create a payment intent with Stripe
      // 2. Confirm the payment
      // 3. Update the user's subscription in your backend
      
      // For now, we'll simulate a successful payment
      const response = await fetch('/api/subscriptions/create', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        },
        body: JSON.stringify({
          plan_id: planId,
          payment_method: 'stripe_placeholder'
        })
      });

      if (response.ok) {
        setSuccess(true);
        onSuccess?.();
      } else {
        throw new Error('Payment failed');
      }
    } catch (err) {
      const errorMessage = 'Payment processing failed. Please try again.';
      setError(errorMessage);
      onError?.(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  if (success) {
    return (
      <Card className="w-full max-w-md mx-auto">
        <CardContent className="pt-6">
          <div className="text-center">
            <CheckCircle className="h-16 w-16 text-green-500 mx-auto mb-4" />
            <h3 className="text-lg font-semibold mb-2">Payment Successful!</h3>
            <p className="text-gray-600">Your subscription to {planName} has been activated.</p>
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card className="w-full max-w-md mx-auto">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <CreditCard className="h-5 w-5" />
          Complete Payment
        </CardTitle>
        <CardDescription>
          Subscribe to {planName} for ${price}/month
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        
        <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
          <p className="text-sm text-yellow-800">
            <strong>Demo Mode:</strong> This is a placeholder payment integration. 
            In production, this would integrate with Stripe's secure payment processing.
          </p>
        </div>

        <div className="space-y-2">
          <p className="text-sm font-medium">Plan Details:</p>
          <div className="bg-gray-50 rounded-lg p-3">
            <div className="flex justify-between">
              <span>Plan:</span>
              <span className="font-medium">{planName}</span>
            </div>
            <div className="flex justify-between">
              <span>Price:</span>
              <span className="font-medium">Rp {price.toLocaleString('id-ID')}/month</span>
            </div>
          </div>
        </div>

        <Button 
          onClick={handlePayment} 
          disabled={loading}
          className="w-full"
        >
          {loading ? (
            <>
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              Processing Payment...
            </>
          ) : (
            `Pay Rp ${price.toLocaleString('id-ID')}/month`
          )}
        </Button>

        <p className="text-xs text-gray-500 text-center">
          By proceeding, you agree to our terms of service and privacy policy.
        </p>
      </CardContent>
    </Card>
  );
}