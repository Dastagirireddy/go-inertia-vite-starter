import { Button } from "@/components/ui/button"
import { Link } from "@inertiajs/react"

export default function Home({ title }) {
  return (
    <div className="p-8">
      <h1 className="text-3xl font-bold">{title}</h1>
      <Button className="mt-4">shadcn works</Button>
      <div>
        <Link href="/about">Go to About</Link>
      </div>
    </div>
  )
}
