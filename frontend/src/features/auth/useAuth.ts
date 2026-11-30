import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { getMe, login, logout, register, type User } from "../../api/auth";

export const ME_KEY = ["auth", "me"] as const;

/**
 * Who is signed in, from GET /api/auth/me (cached by TanStack Query). The browser sends the
 * HttpOnly session cookie automatically; this hook never touches the token.
 * Login/register/logout write the result straight into the cache, so the header updates at once.
 */
export function useAuth() {
  const qc = useQueryClient();
  const me = useQuery({ queryKey: ME_KEY, queryFn: getMe, staleTime: 5 * 60_000, retry: 1 });

  const setUser = (user: User | null) => qc.setQueryData(ME_KEY, user);

  const loginM = useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) => login(email, password),
    onSuccess: setUser,
  });
  const registerM = useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) => register(email, password),
    onSuccess: setUser,
  });
  const logoutM = useMutation({
    mutationFn: logout,
    // The cart lives in localStorage and is deliberately NOT cleared here: it holds no personal
    // data (offer ids only), so a guest keeps their cart across sign-in and sign-out.
    onSettled: () => setUser(null),
  });

  return {
    user: me.data ?? null,
    isLoading: me.isPending,
    login: loginM,
    register: registerM,
    logout: logoutM,
  };
}
