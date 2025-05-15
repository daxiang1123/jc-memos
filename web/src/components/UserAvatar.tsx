import { useEffect, useState } from "react";
import { cn } from "@/utils";

interface Props {
  avatarUrl?: string;
  className?: string;
}

// 创建一个头像缓存，避免重复加载
const avatarCache: Record<string, string> = {};

const UserAvatar = (props: Props) => {
  const { avatarUrl, className } = props;
  const [loadedAvatarUrl, setLoadedAvatarUrl] = useState<string>(avatarCache[avatarUrl || ""] || "");
  
  useEffect(() => {
    // 如果头像URL存在且不在缓存中，预加载它
    if (avatarUrl && !avatarCache[avatarUrl]) {
      const img = new Image();
      img.onload = () => {
        avatarCache[avatarUrl] = avatarUrl;
        setLoadedAvatarUrl(avatarUrl);
      };
      img.onerror = () => {
        // 加载失败时使用默认头像
        avatarCache[avatarUrl] = "/full-logo.webp";
        setLoadedAvatarUrl("/full-logo.webp");
      };
      img.src = avatarUrl;
    }
  }, [avatarUrl]);
  
  // 立即显示缓存的头像或默认头像，避免等待
  const displayAvatarUrl = loadedAvatarUrl || avatarCache[avatarUrl || ""] || "/full-logo.webp";
  
  return (
    <div className={cn(`w-8 h-8 overflow-clip rounded-xl`, className)}>
      <img
        className="w-full h-auto shadow min-w-full min-h-full object-cover dark:opacity-80"
        src={displayAvatarUrl}
        decoding="async"
        fetchPriority="high"
        alt=""
      />
    </div>
  );
};

export default UserAvatar;
