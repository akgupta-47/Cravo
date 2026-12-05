import type { Metadata } from 'next';
import '@fontsource-variable/inter';
import './globals.css';
import StoreProvider from '@/redux/StoreProvider';
import SessionLoader from '@/components/SessionLoader';

export const metadata: Metadata = {
  title: 'Cravo',
  description: 'Groceries from shops near you, at the price they bid',
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="font-sans">
        <StoreProvider>
          <SessionLoader />
          {children}
        </StoreProvider>
      </body>
    </html>
  );
}
