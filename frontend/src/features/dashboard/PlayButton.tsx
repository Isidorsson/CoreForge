import { Gamepad2 } from "lucide-react"
import { useNavigate } from "react-router-dom"
import { PlayClient } from "@wails/go/main/App"
import { Button } from "@/shared/ui/primitives"
import { toast } from "@/shared/ui/toast"

/** Starts the game client, or leads to Settings when none is added yet. */
export function PlayButton({ configured, loading, run }: {
  configured: boolean
  loading: boolean
  run: (key: string, fn: () => Promise<unknown>, title: string) => unknown
}) {
  const navigate = useNavigate()
  const play = () =>
    run("play", () => PlayClient().then(() => toast({ variant: "success", title: "Starting the game" })), "Play")

  return (
    <Button size="sm" variant="outline" loading={loading} onClick={configured ? play : () => navigate("/settings")}>
      <Gamepad2 className="size-3.5" /> {configured ? "Play" : "Add game client"}
    </Button>
  )
}
