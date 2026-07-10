"use client";

import { useEffect, useMemo } from "react";
import { useRouter } from "next/navigation";

import { appPath } from "@/lib/app-path";

export function DirectorDeskClient() {
    const router = useRouter();
    const src = useMemo(() => appPath("/director-desk/app/index.html"), []);

    useEffect(() => {
        function handleMessage(event: MessageEvent) {
            if (event.origin !== window.location.origin) return;
            if (event.data?.type === "storyai:director-desk-close") {
                router.push("/canvas");
            }
        }

        window.addEventListener("message", handleMessage);

        return () => {
            window.removeEventListener("message", handleMessage);
        };
    }, [router]);

    return <iframe title="3D导演台" src={src} className="h-full w-full border-0 bg-[#090909]" allow="fullscreen; clipboard-read; clipboard-write" />;
}
