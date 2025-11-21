import React, { useState, useEffect, useRef } from 'react';
import axios from 'axios';
import { motion, AnimatePresence, useScroll, useTransform } from 'framer-motion';
import { Heart, MessageCircle, Share2, Send, Plus, User, LogOut, Loader2, X, UserPlus, UserMinus, Users, Sparkles, Check, Info } from 'lucide-react';

// --- CONFIG ---
const API_URL = 'http://localhost:3000/api/v1';

// --- MOCK DATA ---
const USER_PROFILES = {
  'user1': { name: 'Alice', color: 'from-pink-500 to-rose-500', avatar: 'A' },
  'user2': { name: 'Bob', color: 'from-blue-500 to-cyan-500', avatar: 'B' },
  'user3': { name: 'Charlie', color: 'from-green-500 to-emerald-500', avatar: 'C' },
  'user4': { name: 'Diana', color: 'from-purple-500 to-violet-500', avatar: 'D' },
  'user5': { name: 'Ethan', color: 'from-orange-500 to-amber-500', avatar: 'E' },
  'user6': { name: 'Fiona', color: 'from-red-500 to-orange-500', avatar: 'F' },
  'user7': { name: 'George', color: 'from-indigo-500 to-blue-500', avatar: 'G' },
};

const getUserProfile = (userId) => {
  return USER_PROFILES[userId] || { 
    name: userId || 'Guest', 
    color: 'from-gray-500 to-slate-500', 
    avatar: (userId?.[0] || '?').toUpperCase() 
  };
};

// --- UTILS ---
const safeStorage = {
  getItem: (key) => {
    try { if (typeof window !== 'undefined' && window.localStorage) return window.localStorage.getItem(key); } catch (e) {}
    return null;
  },
  setItem: (key, value) => {
    try { if (typeof window !== 'undefined' && window.localStorage) window.localStorage.setItem(key, value); } catch (e) {}
  },
  removeItem: (key) => {
    try { if (typeof window !== 'undefined' && window.localStorage) window.localStorage.removeItem(key); } catch (e) {}
  }
};

// --- TOAST NOTIFICATION COMPONENT ---
const Toast = ({ message, type, onClose }) => {
  const bgColor = type === 'success' ? 'bg-green-500' : type === 'error' ? 'bg-red-500' : 'bg-cyan-500';
  const Icon = type === 'error' ? X : Check;

  useEffect(() => {
    const timer = setTimeout(() => onClose(), 3000);
    return () => clearTimeout(timer);
  }, [onClose]);

  return (
    <motion.div 
      initial={{ x: 300, opacity: 0 }} 
      animate={{ x: 0, opacity: 1 }} 
      exit={{ x: 300, opacity: 0 }}
      className={`fixed top-20 right-4 p-4 rounded-xl shadow-xl text-white flex items-center gap-3 z-[100] ${bgColor}`}
    >
      <Icon className="w-5 h-5" />
      <span className="text-sm font-thai">{message}</span>
      <button onClick={onClose} className="ml-2 opacity-70 hover:opacity-100"><X className="w-4 h-4" /></button>
    </motion.div>
  );
};


// --- COMPONENTS ---

const BackgroundOrbs = () => (
  <div className="fixed inset-0 -z-10 overflow-hidden pointer-events-none">
    <motion.div 
      animate={{ x: [0, 100, 0], y: [0, -50, 0] }}
      transition={{ duration: 20, repeat: Infinity, repeatType: "reverse" }}
      className="absolute top-[-10%] left-[-10%] w-[500px] h-[500px] bg-blue-600/30 rounded-full blur-[120px]"
    />
    <motion.div 
      animate={{ x: [0, -100, 0], y: [0, 100, 0] }}
      transition={{ duration: 25, repeat: Infinity, repeatType: "reverse" }}
      className="absolute bottom-[10%] right-[-5%] w-[600px] h-[600px] bg-cyan-600/20 rounded-full blur-[120px]"
    />
  </div>
);

const UserAvatar = ({ userId, size = "md" }) => {
  const profile = getUserProfile(userId);
  const sizeClass = size === "sm" ? "w-8 h-8 text-xs" : size === "lg" ? "w-16 h-16 text-2xl" : "w-12 h-12 text-lg";
  
  return (
    <div className={`${sizeClass} min-w-[2rem] rounded-full bg-gradient-to-tr ${profile.color} p-[2px] shadow-lg shadow-black/20 flex-shrink-0`}>
      <div className="w-full h-full rounded-full bg-[#0a192f] flex items-center justify-center font-black text-white">
        {profile.avatar}
      </div>
    </div>
  );
};

// Sidebar ที่แก้ Z-Index, Padding Bottom และเพิ่ม Toast Error
const Sidebar = ({ currentUserId, onFollowChange, addToast }) => {
  const allUsers = Object.keys(USER_PROFILES).filter(id => id !== currentUserId);
  // ใช้ useRef เพื่อให้สถานะการติดตามคงอยู่แม้จะมีการ re-render อื่นๆ (แต่ไม่ใช่เมื่อเปลี่ยน UserID)
  const [followingStatus, setFollowingStatus] = useState({});

  const handleToggleFollow = async (targetId) => {
    const isFollowing = followingStatus[targetId];
    
    // Optimistic UI Update
    setFollowingStatus(prev => ({ ...prev, [targetId]: !isFollowing }));

    try {
      if (isFollowing) {
        await axios.delete(`${API_URL}/follows/${targetId}`, { headers: { 'X-User-ID': currentUserId } });
        addToast("เลิกติดตามสำเร็จ", 'success');
      } else {
        await axios.post(`${API_URL}/follows`, { following_id: targetId }, { headers: { 'X-User-ID': currentUserId } });
        addToast("ติดตามสำเร็จ", 'success');
      }
      if (onFollowChange) onFollowChange();
    } catch (err) {
      // Logic ดัก Error
      if (err.response && err.response.status === 409) {
        // 409: Already followed -> ปรับสถานะเป็น True (ถ้ากด unfollow แล้วได้ 409 อาจแปลว่า unfollow ไม่สำเร็จ)
        setFollowingStatus(prev => ({ ...prev, [targetId]: isFollowing ? false : true }));
        addToast(isFollowing ? "เลิกติดตามสำเร็จแล้ว" : "ติดตามไปแล้ว", 'success');
      } else {
        // Error อื่นๆ: คืนค่าเดิม และแจ้ง Error
        const status = err.response?.status || 'Unknown';
        setFollowingStatus(prev => ({ ...prev, [targetId]: isFollowing }));
        addToast(`เกิดข้อผิดพลาดในการติดตาม (Status: ${status}) กรุณาตรวจสอบ Backend`, 'error');
      }
    }
  };

  return (
    // Z-index: z-50 เพื่อให้ลอยอยู่บนทุกสิ่ง (รวมถึง FAB)
    <div className="hidden lg:flex fixed right-8 top-32 w-80 flex-col gap-4 max-h-[calc(100vh-150px)] z-50">
      <div className="bg-white/5 backdrop-blur-xl border border-white/10 rounded-[30px] p-6 shadow-2xl flex flex-col overflow-hidden h-full">
        <div className="flex items-center gap-2 mb-4 text-white/80 flex-shrink-0">
          <Users className="w-5 h-5 text-cyan-400" />
          <h3 className="font-bold text-lg">Community</h3>
        </div>
        
        {/* Padding Bottom: pb-32 เพื่อดันรายการขึ้นมาไม่ให้ชน FAB */}
        <div className="space-y-4 overflow-y-auto pr-2 no-scrollbar flex-1 pb-32">
          {allUsers.map(uid => {
            const profile = getUserProfile(uid);
            const isFollowing = followingStatus[uid];
            
            return (
              <div key={uid} className="flex items-center justify-between group p-2 rounded-xl hover:bg-white/5 transition-colors">
                <div className="flex items-center gap-3">
                  <UserAvatar userId={uid} size="sm" />
                  <div>
                    <p className="text-sm font-bold text-white group-hover:text-cyan-400 transition-colors">{profile.name}</p>
                    <p className="text-[10px] text-white/40">@{uid}</p>
                  </div>
                </div>
                <button
                  onClick={() => handleToggleFollow(uid)}
                  className={`p-2 rounded-full transition-all cursor-pointer active:scale-90 ${isFollowing 
                    ? 'bg-green-500/20 text-green-400 border border-green-500/30 hover:bg-red-500/20 hover:text-red-400 hover:border-red-500/30' 
                    : 'bg-white/5 text-white/40 border border-white/10 hover:bg-cyan-500/20 hover:text-cyan-400 hover:border-cyan-500/30'}`}
                >
                  {isFollowing ? <Check className="w-4 h-4" /> : <UserPlus className="w-4 h-4" />}
                </button>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
};

// CommentList: โชว์ ID ผู้เขียนคอมเมนต์อย่างชัดเจน
const CommentList = ({ postId, userId, isOpen }) => {
  const [comments, setComments] = useState([]);
  const [loading, setLoading] = useState(false);
  const [newComment, setNewComment] = useState("");

  // useEffect จะทำงานเมื่อ isOpen เปลี่ยนเป็น True
  useEffect(() => { if (isOpen) fetchComments(); }, [isOpen, userId]); // เพิ่ม userId ใน Dependency List เพื่อบังคับโหลดใหม่เมื่อคนดูเปลี่ยน

  const fetchComments = async () => {
    setLoading(true);
    try {
      // โหลดคอมเมนต์ โดยใช้ userId ของคนดูเป็น Header
      const res = await axios.get(`${API_URL}/posts/${postId}/comments`, { headers: { 'X-User-ID': userId } });
      if (res.data.success) setComments(res.data.data || []);
    } catch (err) {} finally { setLoading(false); }
  };

  const handleSubmit = async () => {
    if (!newComment.trim()) return;
    try {
      // ✅ FIX: เปลี่ยน URL ให้ตรงกับ Backend -> /posts/:id/comments
      await axios.post(`${API_URL}/posts/${postId}/comments`, 
        { content: newComment }, // ส่งแค่ content (Backend จะ map post_id จาก URL)
        { headers: { 'X-User-ID': userId } }
      );
      setNewComment("");
      fetchComments();
    } catch (err) { alert("Failed to comment"); }
  };

  if (!isOpen) return null;

  return (
    <motion.div
      initial={{ height: 0, opacity: 0 }} animate={{ height: "auto", opacity: 1 }} exit={{ height: 0, opacity: 0 }}
      className="mt-4 border-t border-white/10 pt-4"
    >
      <div className="space-y-3 mb-4 max-h-60 overflow-y-auto pr-1 no-scrollbar">
        {loading ? <div className="flex justify-center py-4"><Loader2 className="w-5 h-5 text-cyan-400 animate-spin" /></div> : 
         comments.length > 0 ? comments.map(c => {
            // ดึงโปรไฟล์จาก c.user_id ของคอมเมนต์นั้นๆ (ป้องกัน Ghosting)
            const commenterProfile = getUserProfile(c.user_id);
            return (
              // Key ของคอมเมนต์ก็ต้องเพิ่ม UserID ของคนดูเข้าไปด้วย เพื่อกันบั๊ก
              <div key={`${c.id}-${userId}`} className="bg-white/5 rounded-xl p-3 border border-white/5 flex gap-3">
                <UserAvatar userId={c.user_id} size="sm" />
                <div className="flex-1">
                  <div className="flex justify-between items-baseline">
                    <div className="flex items-center gap-2">
                      <span className="text-xs font-bold text-cyan-400">{commenterProfile.name}</span>
                      <span className="text-[9px] text-white/20">@{c.user_id}</span> {/* โชว์ ID ชัดๆ */}
                    </div>
                    <span className="text-[10px] text-white/30">{new Date(c.created_at).toLocaleTimeString([], {hour:'2-digit', minute:'2-digit'})}</span>
                  </div>
                  <p className="text-sm text-white/90 mt-1 font-thai">{c.content}</p>
                </div>
              </div>
            );
          }) : <p className="text-center text-white/30 text-sm py-2">No comments yet.</p>
        }
      </div>
      <div className="flex items-center gap-2 bg-black/20 p-1 rounded-full border border-white/10">
        <div className="pl-1"><UserAvatar userId={userId} size="sm" /></div>
        <input 
          type="text" value={newComment} onChange={(e) => setNewComment(e.target.value)}
          placeholder={`Reply as ${getUserProfile(userId).name}...`}
          className="flex-1 bg-transparent border-none px-2 text-sm text-white focus:ring-0 placeholder-white/30 font-thai focus:outline-none"
          onKeyDown={(e) => e.key === 'Enter' && handleSubmit()}
        />
        <button onClick={handleSubmit} className="p-2 bg-cyan-500 rounded-full text-white hover:bg-cyan-400"><Send className="w-4 h-4" /></button>
      </div>
    </motion.div>
  );
};

const PostCard = ({ post, currentUserId, onLike, addToast }) => {
  const [isLiked, setIsLiked] = useState(post.is_liked_by_me);
  const [likeCount, setLikeCount] = useState(post.like_count);
  const [isLikeAnimating, setIsLikeAnimating] = useState(false);
  const [showComments, setShowComments] = useState(false);
  // State ภายในของการ์ดนี้ ไม่ควรใช้ในการเช็ค follow/unfollow ควรเช็คจาก feed โดยรวม
  const [isFollowing, setIsFollowing] = useState(false); 

  useEffect(() => {
      setIsLiked(post.is_liked_by_me);
      setLikeCount(post.like_count);
  }, [post]); // รีเซ็ต Like/Count ทุกครั้งที่ post data เปลี่ยน

  const handleLike = async () => {
    const newStatus = !isLiked;
    setIsLiked(newStatus);
    setLikeCount(prev => newStatus ? prev + 1 : prev - 1);
    setIsLikeAnimating(true);
    await onLike(post.id, newStatus);
    setTimeout(() => setIsLikeAnimating(false), 300);
  };

  const handleFollowToggle = async () => {
    // โค้ดนี้ถูกเอาออกไปจาก PostCard แล้ว เพราะควรจัดการที่ Sidebar และ Feed โดยรวม
    addToast("กรุณาใช้ Sidebar ในการติดตามเพื่อน", 'info');
  };

  // ดึงชื่อเจ้าของโพสต์เสมอ (ไม่ใช่คนล็อกอิน)
  const authorProfile = getUserProfile(post.user_id);

  return (
    <motion.div
      initial={{ opacity: 0, y: 50 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true, margin: "-50px" }}
      className="relative w-full max-w-xl mx-auto mb-8 group"
    >
      <div className="relative overflow-hidden bg-white/5 backdrop-blur-xl border border-white/10 rounded-[30px] shadow-2xl p-6 transition-all duration-300 hover:bg-white/10 hover:border-white/20">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center gap-4">
            <UserAvatar userId={post.user_id} />
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-white font-bold text-lg tracking-wide">{authorProfile.name}</h3>
                <span className="text-[10px] text-white/30 font-normal">@{post.user_id}</span>
                {post.user_id !== currentUserId && (
                  // เอาปุ่ม Follow ออกจาก PostCard เพื่อให้ Sidebar เป็นจุดเดียวที่จัดการ Follow
                  <span className="text-[10px] text-cyan-400/50 flex items-center gap-1"><Info className="w-3 h-3"/> Check Sidebar</span>
                )}
              </div>
              <p className="text-white/40 text-xs">{new Date(post.created_at).toLocaleDateString()} • {new Date(post.created_at).toLocaleTimeString([], {hour:'2-digit', minute:'2-digit'})}</p>
            </div>
          </div>
        </div>
        <p className="text-white/90 text-lg leading-relaxed mb-6 font-light whitespace-pre-wrap font-thai">{post.content}</p>
        <div className="h-[1px] w-full bg-gradient-to-r from-transparent via-white/10 to-transparent mb-4" />
        <div className="flex items-center justify-between px-2">
          <div className="flex items-center space-x-6">
            <motion.button whileTap={{ scale: 0.8 }} onClick={handleLike} className="flex items-center space-x-2 group/btn focus:outline-none">
              <div className="relative">
                <Heart className={`w-7 h-7 transition-colors duration-300 ${isLiked ? 'text-rose-500 fill-rose-500' : 'text-white/60 group-hover/btn:text-rose-400'}`} />
                <AnimatePresence>
                  {isLikeAnimating && isLiked && <motion.div initial={{ scale: 0, opacity: 1 }} animate={{ scale: 2, opacity: 0 }} exit={{ opacity: 0 }} className="absolute inset-0 bg-rose-500 rounded-full z-[-1]" />}
                </AnimatePresence>
              </div>
              <span className={`text-sm font-medium transition-colors ${isLiked ? 'text-rose-500' : 'text-white/60'}`}>{likeCount}</span>
            </motion.button>
            <motion.button whileTap={{ scale: 0.9 }} onClick={() => setShowComments(!showComments)} className={`flex items-center space-x-2 focus:outline-none ${showComments ? 'text-cyan-400' : 'text-white/60'}`}>
              <MessageCircle className={`w-6 h-6 transition-colors ${showComments ? 'fill-cyan-400/20' : ''}`} />
              <span className="text-sm font-medium">{post.comment_count}</span>
            </motion.button>
          </div>
          <button className="focus:outline-none"><Share2 className="w-5 h-5 text-white/40 hover:text-white transition-colors" /></button>
        </div>
        {/* FIX Ghosting: บังคับ CommentList ให้ Reset State เมื่อคนดูเปลี่ยน */}
        <AnimatePresence>{showComments && <CommentList key={currentUserId} postId={post.id} userId={currentUserId} isOpen={showComments} />}</AnimatePresence>
      </div>
    </motion.div>
  );
};

const InputModal = ({ isOpen, onClose, onSubmit, title, placeholder }) => {
  const [content, setContent] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);
  if (!isOpen) return null;
  const handleSubmit = async () => {
    if (!content.trim()) return;
    setIsSubmitting(true);
    await onSubmit(content);
    setIsSubmitting(false);
    setContent("");
    onClose();
  };
  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center p-4">
      <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} onClick={onClose} className="absolute inset-0 bg-[#0a192f]/80 backdrop-blur-md" />
      <motion.div initial={{ scale: 0.9, opacity: 0, y: 20 }} animate={{ scale: 1, opacity: 1, y: 0 }} exit={{ scale: 0.9, opacity: 0, y: 20 }} className="relative w-full max-w-lg bg-white/10 border border-white/20 backdrop-blur-2xl rounded-[30px] p-8 shadow-2xl">
        <div className="flex justify-between items-center mb-6"><h2 className="text-2xl font-bold text-white">{title}</h2><button onClick={onClose} className="text-white/50 hover:text-white"><X className="w-6 h-6"/></button></div>
        <textarea value={content} onChange={(e) => setContent(e.target.value)} placeholder={placeholder} className="w-full h-40 bg-black/20 border border-white/10 rounded-2xl p-4 text-white placeholder-white/30 focus:outline-none focus:border-cyan-400/50 focus:ring-1 focus:ring-cyan-400/50 resize-none mb-6 text-lg font-thai" autoFocus />
        <div className="flex justify-end"><motion.button whileHover={{ scale: 1.05 }} whileTap={{ scale: 0.95 }} onClick={handleSubmit} disabled={isSubmitting} className="bg-gradient-to-r from-cyan-500 to-blue-600 text-white px-8 py-3 rounded-full font-bold shadow-lg shadow-cyan-500/20 flex items-center space-x-2 disabled:opacity-50">{isSubmitting ? <Loader2 className="w-4 h-4 animate-spin" /> : <><span>Send</span> <Send className="w-4 h-4" /></>}</motion.button></div>
      </motion.div>
    </div>
  );
};

const LoginOverlay = ({ onLogin }) => {
  const [userId, setUserId] = useState("");
  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center bg-[#0a192f]">
      <BackgroundOrbs />
      <motion.div initial={{ opacity: 0, scale: 0.8 }} animate={{ opacity: 1, scale: 1 }} transition={{ type: "spring", duration: 0.8 }} className="w-full max-w-md p-8 mx-4 bg-white/5 border border-white/10 backdrop-blur-xl rounded-[40px] shadow-2xl text-center">
        <div className="w-20 h-20 bg-gradient-to-tr from-cyan-400 to-blue-600 rounded-full mx-auto mb-6 flex items-center justify-center shadow-lg shadow-cyan-500/30"><Sparkles className="w-10 h-10 text-white" /></div>
        <h1 className="text-3xl font-bold text-white mb-2">Welcome to <span className="text-cyan-400 font-black italic">fakebook</span></h1>
        <p className="text-white/50 mb-8">Try logging in as <span className="text-cyan-400">user1</span>, <span className="text-cyan-400">user2</span>...</p>
        <input type="text" value={userId} onChange={(e) => setUserId(e.target.value)} placeholder="Username ID" className="w-full bg-black/20 border border-white/10 rounded-2xl px-6 py-4 text-white text-center placeholder-white/20 focus:outline-none focus:border-cyan-500/50 mb-6 transition-all" onKeyDown={(e) => e.key === 'Enter' && userId && onLogin(userId)} />
        <motion.button whileHover={{ scale: 1.02 }} whileTap={{ scale: 0.98 }} onClick={() => userId && onLogin(userId)} className="w-full bg-white text-[#0a192f] font-bold py-4 rounded-2xl shadow-xl hover:shadow-white/10 transition-all">Enter World</motion.button>
      </motion.div>
    </div>
  );
};

function App() {
  const [userId, setUserId] = useState(safeStorage.getItem('mini_fb_uid') || "");
  const [posts, setPosts] = useState([]);
  const [loading, setLoading] = useState(false);
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [toasts, setToasts] = useState([]); // สถานะสำหรับ Toast

  const { scrollYProgress } = useScroll();
  const scaleX = useTransform(scrollYProgress, [0, 1], [0, 1]);

  // ฟังก์ชันเพิ่ม Toast
  const addToast = (message, type = 'info') => {
    const id = Date.now();
    setToasts(prev => [...prev, { id, message, type }]);
    setTimeout(() => setToasts(prev => prev.filter(t => t.id !== id)), 3300);
  };

  const fetchFeed = async () => {
    if (!userId) return;
    setLoading(true);
    try {
      const res = await axios.get(`${API_URL}/feed?limit=50&offset=0`, { headers: { 'X-User-ID': userId } });
      if (res.data.success) setPosts(res.data.data.posts || []);
    } catch (err) { 
      console.error("Fetch error", err); 
      addToast("ไม่สามารถโหลด Feed ได้", 'error');
    } finally { setLoading(false); }
  };

  useEffect(() => { 
    if (userId) {
      addToast(`เข้าสู่ระบบในฐานะ ${getUserProfile(userId).name}`, 'info');
      fetchFeed();
    }
  }, [userId]);

  const handleLogin = (id) => { safeStorage.setItem('mini_fb_uid', id); setUserId(id); };
  const handleLogout = () => { 
    safeStorage.removeItem('mini_fb_uid'); 
    setUserId(""); 
    setPosts([]); 
    addToast("ออกจากระบบแล้ว", 'success');
  };

  const handleCreatePost = async (content) => {
    try {
      await axios.post(`${API_URL}/posts`, { content }, { headers: { 'X-User-ID': userId } });
      setIsCreateModalOpen(false);
      addToast("โพสต์สำเร็จแล้ว", 'success');
      fetchFeed();
    } catch (err) { addToast("ไม่สามารถโพสต์ได้", 'error'); }
  };

  const handleLike = async (postId, isLiked) => {
    try {
      const url = `${API_URL}/likes${isLiked ? '' : '/' + postId}`;
      const method = isLiked ? 'post' : 'delete';
      const data = isLiked ? { post_id: postId } : {};
      await axios({ method, url, data, headers: { 'X-User-ID': userId } });
    } catch (err) { console.error("Like error", err); }
  };

  if (!userId) return <LoginOverlay onLogin={handleLogin} />;
  const userProfile = getUserProfile(userId);

  return (
    <div className="min-h-screen relative pb-24 flex">
      <BackgroundOrbs />
      <motion.div className="fixed top-0 left-0 right-0 h-1 bg-gradient-to-r from-cyan-400 to-blue-600 origin-left z-50" style={{ scaleX }} />
      <div className="fixed top-0 left-0 right-0 z-40 px-6 py-4 flex justify-between items-center bg-[#0a192f]/80 backdrop-blur-lg border-b border-white/5">
        <h1 className="text-2xl font-black tracking-tighter bg-gradient-to-r from-cyan-400 to-blue-500 bg-clip-text text-transparent italic">fakebook</h1>
        <div className="flex items-center space-x-4">
          <div className="flex items-center gap-2 px-4 py-1.5 rounded-full bg-white/5 border border-white/10">
            <UserAvatar userId={userId} size="sm" />
            <span className="text-sm text-white font-bold">{userProfile.name}</span>
          </div>
          <button onClick={handleLogout} className="p-2 rounded-full bg-white/5 hover:bg-red-500/20 hover:text-red-400 transition-all"><LogOut className="w-5 h-5" /></button>
        </div>
      </div>
      
      <div className="flex-1 pt-32 px-4 lg:mr-80">
        <div className="max-w-xl mx-auto">
          <div className="flex justify-between items-end mb-8 px-2">
            <h2 className="text-4xl font-bold text-white">News Feed</h2>
            <button onClick={fetchFeed} className="text-cyan-400 text-sm hover:text-cyan-300">Refresh</button>
          </div>
          {loading ? <div className="flex justify-center py-20"><Loader2 className="w-10 h-10 text-cyan-400 animate-spin" /></div> : 
           <AnimatePresence>
             {posts.length > 0 ? posts.map((post) => (
               // Key ถูกต้องแล้ว: บังคับให้ PostCard ถูกสร้างใหม่เมื่อเปลี่ยน User
               <PostCard key={`${post.id}-${userId}`} post={post} currentUserId={userId} onLike={handleLike} addToast={addToast} />
             )) : <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="text-center py-20 text-white/30"><p className="mb-2">No posts yet.</p><p className="text-xs">Try following someone from the sidebar!</p></motion.div>}
           </AnimatePresence>
          }
        </div>
      </div>

      <Sidebar currentUserId={userId} onFollowChange={fetchFeed} addToast={addToast} />

      <motion.button whileHover={{ scale: 1.1, rotate: 90 }} whileTap={{ scale: 0.9 }} onClick={() => setIsCreateModalOpen(true)} className="fixed bottom-8 right-8 w-16 h-16 bg-gradient-to-tr from-cyan-500 to-blue-600 rounded-full flex items-center justify-center shadow-lg shadow-cyan-500/40 z-40 border border-white/20 lg:right-96">
        <Plus className="w-8 h-8 text-white" />
      </motion.button>

      <AnimatePresence>{isCreateModalOpen && <InputModal isOpen={isCreateModalOpen} onClose={() => setIsCreateModalOpen(false)} onSubmit={handleCreatePost} title={`Post as ${userProfile.name}`} placeholder="What's on your mind?" />}</AnimatePresence>

      {/* แสดง Toast Notifications */}
      <AnimatePresence>
        {toasts.map(toast => (
          <Toast key={toast.id} message={toast.message} type={toast.type} onClose={() => setToasts(prev => prev.filter(t => t.id !== toast.id))} />
        ))}
      </AnimatePresence>
    </div>
  );
}

export default App;