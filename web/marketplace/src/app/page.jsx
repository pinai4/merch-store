import Link from "next/link";

import { Button } from "@merch-store/ui/components/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@merch-store/ui/components/card";

/** Home page; a placeholder until the product listing replaces it. */
export default function HomePage() {
  return (
    <main className="flex flex-col gap-6">
      <h1 className="text-3xl font-bold tracking-tight">Merch Store</h1>
      <Card className="max-w-xl">
        <CardHeader>
          <CardTitle>
            <h2>Coming soon</h2>
          </CardTitle>
          <CardDescription>The marketplace is being built.</CardDescription>
        </CardHeader>
        <CardContent>
          <Button asChild>
            <Link href="/">Browse products</Link>
          </Button>
        </CardContent>
      </Card>
    </main>
  );
}
