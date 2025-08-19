'use client';

import React, { useState, useEffect } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Loader2, CreditCard, CheckCircle, ExternalLink, Copy, Clock } from 'lucide-react';

interface PaymentChannel {
  code: string;
  name: string;
  type: string;
  fee_merchant: {
    flat: number;
    percent: number;
  };
  fee_customer: {
    flat: number;
    percent: number;
  };
  total_fee: {
    flat: number;
    percent: number;
  };
  minimum_fee: number;
  maximum_fee: number;
  icon_url: string;
  active: boolean;
}

interface OrderItem {
  sku: string;
  name: string;
  price: number;
  quantity: number;
  subtotal: number;
  product_url: string;
  image_url: string;
}

interface PaymentInstruction {
  title: string;
  steps: string[];
}

interface PaymentData {
  id: string;
  reference: string;
  merchant_ref: string;
  payment_selection_type: string;
  payment_method: string;
  payment_name: string;
  customer_name: string;
  customer_email: string;
  customer_phone: string;
  callback_url: string;
  return_url: string;
  amount: number;
  fee_merchant: number;
  fee_customer: number;
  total_fee: number;
  amount_received: number;
  pay_code?: string;
  pay_url?: string;
  checkout_url: string;
  status: string;
  expired_time: number;
  qr_string: string;
  qr_url: string;
  order_items: OrderItem[];
  instructions: PaymentInstruction[];
  tripay_reference: string;
  payment_url?: string;
  payment_code?: string;
  expired_at?: string;
}

interface TripayCheckoutProps {
  planId: string;
  planName: string;
  price: number;
  onSuccess?: () => void;
  onError?: (error: string) => void;
}

export default function TripayCheckout({ planId, planName, price, onSuccess, onError }: TripayCheckoutProps) {
  const [loading, setLoading] = useState(false);
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState('');
  const [paymentChannels, setPaymentChannels] = useState<PaymentChannel[]>([]);
  const [selectedChannel, setSelectedChannel] = useState<string>('');
  const [paymentData, setPaymentData] = useState<PaymentData | null>(null);
  const [loadingChannels, setLoadingChannels] = useState(true);
  const [timeLeft, setTimeLeft] = useState<string>('');

  useEffect(() => {
    fetchPaymentChannels();
  }, []);

  useEffect(() => {
    if (paymentData?.expired_at) {
      const timer = setInterval(() => {
        const now = new Date().getTime();
        const expiry = new Date(paymentData.expired_at!).getTime();
        const difference = expiry - now;

        if (difference > 0) {
          const hours = Math.floor((difference % (1000 * 60 * 60 * 24)) / (1000 * 60 * 60));
          const minutes = Math.floor((difference % (1000 * 60 * 60)) / (1000 * 60));
          const seconds = Math.floor((difference % (1000 * 60)) / 1000);
          setTimeLeft(`${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`);
        } else {
          setTimeLeft('Expired');
          clearInterval(timer);
        }
      }, 1000);

      return () => clearInterval(timer);
    }
  }, [paymentData?.expired_at]);

  const fetchPaymentChannels = async () => {
    try {
      const response = await fetch('http://localhost:8080/api/v1/payment-channels', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        }
      });

      if (response.ok) {
        const result = await response.json();
        if (result.success && result.data && result.data.data) {
          setPaymentChannels(result.data.data);
        } else {
          throw new Error(result.message || 'Failed to load payment channels');
        }
      } else {
        throw new Error('Failed to load payment channels');
      }
    } catch (err) {
      console.error('Error fetching payment channels:', err);
      setError('Failed to load payment methods. Please try again.');
    } finally {
      setLoadingChannels(false);
    }
  };

  const handlePayment = async () => {
    if (!selectedChannel) {
      setError('Please select a payment method');
      return;
    }

    setLoading(true);
    setError('');

    try {
      const response = await fetch('http://localhost:8080/api/v1/payments', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        },
        body: JSON.stringify({
          plan_id: parseInt(planId),
          payment_method: selectedChannel
        })
      });

      const result = await response.json();

      if (response.ok && result.success) {
        setPaymentData(result.data);
      } else {
        throw new Error(result.message || 'Payment creation failed');
      }
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Payment processing failed. Please try again.';
      setError(errorMessage);
      onError?.(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
  };

  const checkPaymentStatus = async () => {
    if (!paymentData) return;

    try {
      const response = await fetch(`http://localhost:8080/api/v1/payments/${paymentData.id}`, {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('token')}`
        }
      });

      const result = await response.json();

      if (response.ok && result.success) {
        if (result.data.status === 'paid') {
          setSuccess(true);
          onSuccess?.();
        } else if (result.data.status === 'expired' || result.data.status === 'failed') {
          setError('Payment has expired or failed. Please try again.');
          setPaymentData(null);
        }
      }
    } catch (err) {
      console.error('Error checking payment status:', err);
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

  if (paymentData) {
    return (
      <div className="w-full max-w-4xl mx-auto space-y-6">
        {/* Payment Header */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <CreditCard className="h-5 w-5" />
              Complete Payment - {paymentData.payment_name}
            </CardTitle>
            <CardDescription>
              Payment for {planName} - Rp {paymentData.amount.toLocaleString('id-ID')}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="flex items-center justify-between">
                  <span className="font-medium">Payment Status:</span>
                  <Badge variant={paymentData.status === 'UNPAID' ? 'secondary' : paymentData.status === 'PAID' ? 'default' : 'destructive'}>
                    {paymentData.status}
                  </Badge>
                </div>
                <div className="flex items-center justify-between">
                  <span className="font-medium">Time Remaining:</span>
                  <div className="flex items-center gap-1">
                    <Clock className="h-4 w-4" />
                    <span className={timeLeft === 'Expired' ? 'text-red-500' : 'text-green-600'}>
                      {timeLeft}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Payment Details */}
          <Card>
            <CardHeader>
              <CardTitle>Payment Details</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-3">
                <div className="flex justify-between items-center">
                  <span>Reference:</span>
                  <div className="flex items-center gap-2">
                    <code className="bg-gray-100 px-2 py-1 rounded text-sm">
                      {paymentData.reference}
                    </code>
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => copyToClipboard(paymentData.reference)}
                    >
                      <Copy className="h-3 w-3" />
                    </Button>
                  </div>
                </div>

                <div className="flex justify-between items-center">
                  <span>Merchant Ref:</span>
                  <code className="bg-gray-100 px-2 py-1 rounded text-sm">
                    {paymentData.merchant_ref}
                  </code>
                </div>

                <div className="flex justify-between items-center">
                  <span>Customer:</span>
                  <span className="font-medium">{paymentData.customer_name}</span>
                </div>

                <div className="flex justify-between items-center">
                  <span>Email:</span>
                  <span className="text-sm">{paymentData.customer_email}</span>
                </div>

                <div className="border-t pt-3 space-y-2">
                  <div className="flex justify-between items-center">
                    <span>Amount:</span>
                    <span className="font-medium">Rp {paymentData.amount.toLocaleString('id-ID')}</span>
                  </div>
                  <div className="flex justify-between items-center text-sm">
                    <span>Merchant Fee:</span>
                    <span>Rp {paymentData.fee_merchant.toLocaleString('id-ID')}</span>
                  </div>
                  <div className="flex justify-between items-center text-sm">
                    <span>Customer Fee:</span>
                    <span>Rp {paymentData.fee_customer.toLocaleString('id-ID')}</span>
                  </div>
                  <div className="flex justify-between items-center text-sm">
                    <span>Total Fee:</span>
                    <span>Rp {paymentData.total_fee.toLocaleString('id-ID')}</span>
                  </div>
                  <div className="flex justify-between items-center font-medium border-t pt-2">
                    <span>Amount Received:</span>
                    <span>Rp {paymentData.amount_received.toLocaleString('id-ID')}</span>
                  </div>
                </div>
              </div>

              <div className="flex gap-2">
                <Button
                  onClick={() => window.open(paymentData.checkout_url, '_blank')}
                  className="flex-1"
                >
                  <ExternalLink className="mr-2 h-4 w-4" />
                  Pay Now
                </Button>
                <Button
                  onClick={checkPaymentStatus}
                  variant="outline"
                  className="flex-1"
                >
                  Check Status
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* QR Code */}
          <Card>
            <CardHeader>
              <CardTitle>QR Code Payment</CardTitle>
              <CardDescription>Scan the QR code below to complete payment</CardDescription>
            </CardHeader>
            <CardContent className="text-center space-y-4">
              {paymentData.qr_url && (
                <div className="flex justify-center">
                  <img 
                    src={paymentData.qr_url} 
                    alt="Payment QR Code" 
                    className="w-48 h-48 border rounded-lg"
                    onError={(e) => {
                      (e.target as HTMLImageElement).style.display = 'none';
                    }}
                  />
                </div>
              )}
              {paymentData.qr_string && (
                <div className="space-y-2">
                  <p className="text-sm font-medium">QR String:</p>
                  <code className="bg-gray-100 px-2 py-1 rounded text-xs break-all">
                    {paymentData.qr_string}
                  </code>
                </div>
              )}
            </CardContent>
          </Card>
        </div>

        {/* Order Items */}
        {paymentData.order_items && paymentData.order_items.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Order Items</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                {paymentData.order_items.map((item, index) => (
                  <div key={index} className="flex justify-between items-center p-3 bg-gray-50 rounded-lg">
                    <div className="flex-1">
                      <p className="font-medium">{item.name}</p>
                      {item.sku && <p className="text-sm text-gray-500">SKU: {item.sku}</p>}
                    </div>
                    <div className="text-right">
                      <p className="font-medium">Rp {item.price.toLocaleString('id-ID')} x {item.quantity}</p>
                      <p className="text-sm text-gray-500">Subtotal: Rp {item.subtotal.toLocaleString('id-ID')}</p>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        )}

        {/* Payment Instructions */}
        {paymentData.instructions && paymentData.instructions.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Payment Instructions</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="space-y-6">
                {paymentData.instructions.map((instruction, index) => (
                  <div key={index} className="space-y-3">
                    <h4 className="font-medium text-lg">{instruction.title}</h4>
                    <ol className="list-decimal list-inside space-y-2 text-sm">
                      {instruction.steps.map((step, stepIndex) => (
                        <li key={stepIndex} className="text-gray-700">{step}</li>
                      ))}
                    </ol>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        )}

        <div className="text-center">
          <p className="text-xs text-gray-500">
            Please complete the payment before the time expires. The page will automatically update when payment is confirmed.
          </p>
        </div>
      </div>
    );
  }

  return (
    <Card className="w-full max-w-md mx-auto">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <CreditCard className="h-5 w-5" />
          Select Payment Method
        </CardTitle>
        <CardDescription>
          Subscribe to {planName} for Rp {price.toLocaleString('id-ID')}/month
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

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

        {loadingChannels ? (
          <div className="text-center py-4">
            <Loader2 className="h-6 w-6 animate-spin mx-auto mb-2" />
            <p className="text-sm text-gray-600">Loading payment methods...</p>
          </div>
        ) : (
          <div className="space-y-2">
            <p className="text-sm font-medium">Payment Method:</p>
            <div className="space-y-2 max-h-48 overflow-y-auto">
              {paymentChannels.map((channel) => (
                <div
                  key={channel.code}
                  className={`border rounded-lg p-3 cursor-pointer transition-colors ${
                    selectedChannel === channel.code
                      ? 'border-blue-500 bg-blue-50'
                      : 'border-gray-200 hover:border-gray-300'
                  }`}
                  onClick={() => setSelectedChannel(channel.code)}
                >
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-3">
                      <img
                        src={channel.icon_url}
                        alt={channel.name}
                        className="w-8 h-8 object-contain"
                        onError={(e) => {
                          (e.target as HTMLImageElement).style.display = 'none';
                        }}
                      />
                      <div>
                        <p className="font-medium text-sm">{channel.name}</p>
                        <p className="text-xs text-gray-500">{channel.type}</p>
                      </div>
                    </div>
                    {channel.total_fee && (channel.total_fee.flat > 0 || channel.total_fee.percent > 0) ? (
                      <div className="text-xs text-gray-500">
                        Fee: {channel.total_fee?.percent > 0 && `${channel.total_fee.percent}%`}
                        {channel.total_fee?.flat > 0 && ` +Rp${channel.total_fee.flat.toLocaleString('id-ID')}`}
                      </div>
                    ) : (
                      <Badge variant="secondary" className="text-xs">Free</Badge>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        <Button
          onClick={handlePayment}
          disabled={loading || !selectedChannel || loadingChannels}
          className="w-full"
        >
          {loading ? (
            <>
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              Creating Payment...
            </>
          ) : (
            `Create Payment`
          )}
        </Button>

        <p className="text-xs text-gray-500 text-center">
          By proceeding, you agree to our terms of service and privacy policy.
        </p>
      </CardContent>
    </Card>
  );
}