import { useState } from "react"
import { FolderSearch, Gamepad2 } from "lucide-react"
import { BrowseForClient, SetClient } from "@wails/go/main/App"
import { runAction } from "@/shared/hooks/useAppData"
import { isWindows } from "@/shared/lib/platform"
import { Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Input, Label } from "@/shared/ui/primitives"
import { toast } from "@/shared/ui/toast"
import type { main } from "@wails/go/models"

/** Keyed by the saved client in the parent, so drafts reset when it changes. */
export function ClientCard({ client }: { client: main.AppState["settings"]["client"] }) {
  const [path, setPath] = useState(client?.path ?? "")
  const [prefix, setPrefix] = useState(client?.winePrefix ?? "")
  const [args, setArgs] = useState(client?.args ?? "")

  const browse = () =>
    runAction(BrowseForClient, "Browse")
      .then((picked) => picked && setPath(picked))
      .catch(() => {})

  const save = () =>
    runAction(() => SetClient(path.trim(), prefix.trim(), args.trim()), "Save game client")
      .then(() => toast({ variant: "success", title: path.trim() ? "Game client saved" : "Game client removed" }))
      .catch(() => {})

  return (
    <Card>
      <CardHeader>
        <div className="flex items-center gap-2">
          <Gamepad2 className="size-4 text-muted-foreground" />
          <CardTitle>Game client</CardTitle>
        </div>
        <CardDescription>Your WoW client, started with Play on the dashboard.</CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="space-y-1.5">
          <Label htmlFor="client-path">Client folder, Wow.exe or start script</Label>
          <div className="flex gap-2">
            <Input
              id="client-path"
              value={path}
              onChange={(e) => setPath(e.target.value)}
              placeholder={isWindows ? "C:\\Games\\WoW\\Wow.exe" : "/path/to/WoW/Wow.exe"}
              className="font-mono"
            />
            <Button variant="outline" onClick={browse}>
              <FolderSearch className="size-3.5" /> Browse
            </Button>
          </div>
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="client-args">Launch options</Label>
          <Input
            id="client-args"
            value={args}
            onChange={(e) => setArgs(e.target.value)}
            placeholder="-windowed"
            className="font-mono"
          />
        </div>
        {!isWindows && (
          <div className="space-y-1.5">
            <Label htmlFor="client-prefix">Wine prefix</Label>
            <Input
              id="client-prefix"
              value={prefix}
              onChange={(e) => setPrefix(e.target.value)}
              placeholder="~/.wine"
              className="font-mono"
            />
            <p className="text-xs text-muted-foreground">
              Leave blank for Wine's default. Not used when you choose a start script.
            </p>
          </div>
        )}
        <Button size="sm" variant="secondary" onClick={save}>
          Save client
        </Button>
      </CardContent>
    </Card>
  )
}
