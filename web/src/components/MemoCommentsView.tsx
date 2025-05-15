import { MessageCircleIcon } from "lucide-react";
import { memo, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import UserAvatar from "@/components/UserAvatar";
import { useMemoStore } from "@/store/v1";
import { userStore } from "@/store/v2";
import { Memo, MemoRelation, MemoRelation_Type } from "@/types/proto/api/v1/memo_service";
import { User } from "@/types/proto/api/v1/user_service";
import { cn } from "@/utils";
import { useTranslate } from "@/utils/i18n";

interface Props {
  memo: Memo;
  relations: MemoRelation[];
  parentPage?: string;
  maxComments?: number;
}

// 创建一个辅助组件来显示单个评论
const CommentItem = memo(({ commentMemo, parentMemo, parentPage }: { commentMemo: Memo; parentMemo: Memo; parentPage?: string }) => {
  const [creator, setCreator] = useState<User | undefined>(userStore.getUserByName(commentMemo.creator));
  
  // 确保用户信息已加载
  useEffect(() => {
    if (!creator && commentMemo.creator) {
      userStore.getOrFetchUserByName(commentMemo.creator).then(user => {
        if (user) {
          setCreator(user);
        }
      });
    }
  }, [commentMemo.creator, creator]);
  
  // 如果没有创建者信息，显示一个占位符
  const displayName = creator ? (creator.nickname || creator.username) : "用户";
  
  return (
    <Link
      key={commentMemo.name}
      className="w-full flex items-start gap-2 hover:bg-gray-50 dark:hover:bg-zinc-800 p-1 pl-2 rounded-md transition-colors bg-gray-50 dark:bg-zinc-900"
      to={`/${parentMemo.name}#comments`}
      viewTransition
      state={{
        from: parentPage,
      }}
    >
      <div className="shrink-0 mt-0.5">
        <UserAvatar 
          className="!w-4 !h-4" 
          avatarUrl={creator?.avatarUrl} 
        />
      </div>
      <div className="flex-1 flex flex-col">
        <div className="flex items-center gap-1 text-xs text-gray-500 dark:text-gray-400">
          <span>{displayName}:</span>
        </div>
        <div className="w-full text-sm text-gray-800 dark:text-gray-300">{commentMemo.content}</div>
      </div>
    </Link>
  );
});

const MemoCommentsView = (props: Props) => {
  const t = useTranslate();
  const { memo, relations: relationList, parentPage, maxComments = 2 } = props;
  const memoStore = useMemoStore();
  const [commentMemos, setCommentMemos] = useState<Memo[]>([]);
  
  // 评论是从评论 memo 指向原始 memo 的关系
  // 所以评论 memo 是 relation.memo，原始 memo 是 relation.relatedMemo
  const commentRelations = relationList
    .filter((relation) => relation.type === MemoRelation_Type.COMMENT && relation.relatedMemo?.name === memo.name)
    .slice(0, maxComments); // 只显示指定数量的评论
  
  // 使用 useEffect 异步获取评论内容和用户信息
  useEffect(() => {
    const fetchCommentMemosAndUsers = async () => {
      const memos: Memo[] = [];
      for (const relation of commentRelations) {
        if (relation.memo?.name) {
          try {
            // 尝试获取完整的评论 memo 对象
            const commentMemo = await memoStore.getOrFetchMemoByName(relation.memo.name);
            if (commentMemo) {
              // 预加载评论作者信息
              if (commentMemo.creator) {
                await userStore.getOrFetchUserByName(commentMemo.creator);
              }
              memos.push(commentMemo);
            }
          } catch (error) {
            console.error("Failed to fetch comment memo:", error);
          }
        }
      }
      setCommentMemos(memos);
    };
    
    fetchCommentMemosAndUsers();
  }, [memo.name, commentRelations.length]);
  
  const commentAmount = relationList.filter(
    (relation) => relation.type === MemoRelation_Type.COMMENT && relation.relatedMemo?.name === memo.name
  ).length;

  if (commentAmount === 0) {
    return null;
  }
  
  // 添加调试日志
  console.log("MemoCommentsView: memo.name=", memo.name, "commentAmount=", commentAmount, "commentMemos=", commentMemos);

  return (
    <div className="w-full mt-2 pt-2 border-t border-gray-100 dark:border-zinc-700">
      <div className="w-full flex flex-col gap-2">
        {commentMemos.map((commentMemo) => (
          <CommentItem 
            key={commentMemo.name}
            commentMemo={commentMemo}
            parentMemo={memo}
            parentPage={parentPage}
          />
        ))}
        
        {commentAmount > maxComments && (
          <Link
            className="w-full flex items-center justify-center text-xs text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 py-1 hover:bg-gray-100 dark:hover:bg-zinc-800 rounded-md transition-colors"
            to={`/${memo.name}#comments`}
            viewTransition
            state={{
              from: parentPage,
            }}
          >
            <MessageCircleIcon className="w-3 h-3 mr-1" />
            {t("common.expand")}
          </Link>
        )}
      </div>
    </div>
  );
};

export default memo(MemoCommentsView);
