---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:ahier-classes
1. $\Pi_2$、ブロック $\forall \forall$ および $\exists \exists$ を含む。
2. はい: $W_e \ne \emptyset \iff \exists x \, \exists s \, T(e, x, s)$、短縮すると 1 つの $\exists$ が得られます。
3. 証人 $v$ は $y$ に依存しており、1 つの番号ですべての証人 $v_0, \dots, v_{z - 1}$ を保持する必要があります。
:::

::: answer chk:ahier-index-sets
1. $e \in E \iff \forall x \, \forall s \, \neg T(e, x, s)$、つまり$\Pi_1$。
2. $W_{g(x)} = \mathbb{N}$: 各検索は $z = 0$ で終了します。
3. そのためには、$\mathrm{Tot}$ が $\Sigma_2$ である必要がありますが、@sec:ahier-post はそうでないことを示しています。
:::

::: answer chk:ahier-oracles
1. $14$、$15$、$16$、$17$の4つの質問をし、$17$を出力します。
2. オラクル $\emptyset$ の場合、プログラムは通常のプログラムであり、$K$ は決定可能ではありません (@thm:halt-halting)。
3. はい、@prop:ahier-preorder によります。必ずしも $\le_m$ ではありません: $K \le_m \overline{K}$ は $K$ を一致させるため、決定可能です (@thm:cenum-complement)。
:::

::: answer chk:ahier-jump
1. $\emptyset'$ は c.e.です。 by @thm:ahier-jump。 $\emptyset''$ は $\Pi_2$ (@thm:ahier-proper) ではないため、$\Sigma_1$ ではありません。
2. $A \equiv_T \emptyset$、つまり $A' \equiv_T \emptyset' \equiv_T K$ by @prop:ahier-jump-monotone。
3. はい: $A \le_m B$ は $A \le_T B$ を与え、次に $A' \le_1 B'$ を与えます。
:::

::: answer chk:ahier-post
1. $\mathrm{Tot}$ は $\Pi_2$、つまり $\Delta_3$、つまり $\mathrm{Tot} \le_T \emptyset''$ です。 $\mathrm{Tot} \le_T \emptyset'$ は $\Delta_2$ になり、したがって $\Sigma_2$ になりますが、そうではありません。
2. それ以外の場合、$D$ は、$\sigma$ が $C$ のメンバーに対して「いいえ」と回答する実行をチェックする可能性があります。
3. これらは $\Delta_3$ セットで、その中には $\mathrm{Fin}$ と $\mathrm{Tot}$ があります。
:::

::: answer chk:ahier-limit
1. $1 - g(e, s)$、$g$ は $K$ の推測です。変更されるのは最大でも 1 回です。
2. すべての $s$ に対する $0$: $P_{22}$ は入力がない場合に停止します。
3. $g(x, s)$ は $s$ ステップのみを実行します。
:::

::: answer chk:ahier-truth
1. $\Sigma_1$ ですので、c.e.その補数は、@prop:ahier-truth のパート 1 による $K \le_m \mathrm{Tr}_{\Sigma_1}$ ではないため、$\overline{K}$ は c.e. になります。
2. $x$ が異なると、異なる数値 $\bar{x}$ が与えられます。
3. はい。 $\neg$ を $\Pi_2$ 文 $\psi$ に移動すると、計算上、$\neg \psi$ と論理的に同等の $\Sigma_2$ 文 $\psi^*$ が得られます。次に、$\psi$ は、$\ulcorner \psi^* \urcorner \notin \mathrm{Tr}_{\Sigma_2}$、つまり $\Pi_2$ 条件のときに真となります。
:::

::: answer chk:ahier-link-ordinals
1. いいえ、$\emptyset^{(n + 1)} \le_m \emptyset^{(\omega)}$ です。したがって、@thm:ahier-jump に対して $\emptyset^{(n + 1)} \le_T \emptyset^{(n)}$ が得られます。
2. $(1, 0)$ のペア。
3. $x \ne 0$ および ($y = 0$ または $x < y$) の場合、$x \prec y$: $0$ が最後になります。
:::

## 演習

::: solution exr:ahier-place
1. 有界なので、$\Delta_1$: $\bar{1} < x \wedge \forall y < x \, \forall z < x \, \neg (y \cdot z = x)$。
2. $\forall n \, \exists x \, \exists s \, (n < x \wedge T(e, x, s))$、つまり$\Pi_2$。これは $\overline{\mathrm{Fin}}$ であり、@prop:ahier-fin によって $\Pi_2$ が完成したものであり、$\Sigma_2$ ではありません。
3. $\exists s \, (T(e, 0, s) \wedge U(s) = 7)$、つまり$\Sigma_1$。 $\Pi_1$ ではありません: プログラム $h(e)$ は入力を無視し、$e$ 上で $P_e$ を実行し、$7$ を出力します (s-m-n)。
:::

::: solution exr:ahier-one-quantifier
$\forall w \, R(\pi_1(w), \pi_2(w), z)$。 2 番目は $\exists x \, \forall v \, \exists w \, R(x, \pi_1(v), \pi_2(v), w)$、つまり $\Sigma_3$ 形式になります。一般に、より短い形式は存在しません。$\mathrm{Cof}$ はこの形状を持ち、$\Sigma_3$ 完全です。
:::

::: solution exr:ahier-sigma-two
はい: 新しい変数の最後に $\forall$ を追加します。いいえ: $\mathrm{Fin}$ は $\Pi_2$ (@sec:ahier-post) ではなく $\Sigma_2$ であり、すべての $\Sigma_1$ セットは $\Pi_2$ です。
:::

::: solution exr:ahier-both
$\mathrm{ask}(1, 6), \mathrm{inc}(1), \mathrm{ask}(1, 6), \mathrm{inc}(0), \mathrm{halt}, \mathrm{halt}$。 「いいえ」の場合は、$R_0 = 0$ を使用して命令 $6$ にジャンプします。テスト `TestBoth` は、$x < 40$ の素数を使用してそれをチェックします。
:::

::: solution exr:ahier-rec
$W_e$ は、$\exists d \, \forall x \, \big( (x \in W_e \vee x \in W_d) \wedge \neg (x \in W_e \wedge x \in W_d) \big)$ のときに正確に決定可能です。ブラケットは $\Sigma_1 \wedge \Pi_1$ であるため、$\Delta_2$ となるため、その $\forall x$ は @thm:ahier-closure による $\Pi_2$ となり、全体は $\Sigma_3$ になります。
:::

::: solution exr:ahier-eq
$\pi(a, b) \in \mathrm{Eq}$ は、すべての $x$ および $s$ の場合、$T(a, x, s)$ は $\exists t \, (T(b, x, t) \wedge U(t) = U(s))$ を意味し、$a$ と $b$ を入れ替えた場合も同様です。 $\Pi_2$です。 s-m-n 定理により、$h(e)$ が $x$ で $P_e$ を実行し、$0$ を出力し、$z$ が定数 $0$ を計算します。次に$e \in \mathrm{Tot} \iff \pi(h(e), z) \in \mathrm{Eq}$。次に、@thm:ahier-tot と @prop:rice-transitive を使用します。
:::

::: solution exr:ahier-empty
$E$ は @chk:ahier-index-sets による $\Pi_1$ です。 $\overline{A} = W_a$ の場合、$f(x)$ はその入力を無視し、$x$ で $P_a$ を実行します。続いて$W_{f(x)} = \emptyset \iff x \in A$。
:::

::: solution exr:ahier-delta-two
オラクル $K$ を使用して、$\lfloor x / 2 \rfloor$ について質問し、その答えを奇数の $x$ と交換します。つまり、$A \le_T K \le_T \emptyset'$ (@prop:ahier-empty-jump)、$A$ は、@thm:ahier-limit による $\Delta_2$ になります。マップ $x \mapsto 2x + 1$ は $\overline{K}$ を $A$ に縮小し、$x \mapsto 2x$ は $\overline{K}$ を $\overline{A}$ に縮小するため、$A$ も $\overline{A}$ も c.e. ではありません。
:::

::: solution exr:ahier-once
$A = W_e$ の場合は、$g(x, 0) = 0$ にし、$s \ge 1$ の場合は、$P_e$ が $s - 1$ ステップ内の $x$ で停止したときに $g(x, s) = 1$ にします。逆に、そのような推測は $1$ から $0$ には決して戻らないので、$x \in A \iff \exists s \, g(x, s) = 1$、つまり $A$ は c.e. になります。 by @prop:cenum-projection。
:::

::: solution exr:ahier-pairs-jump
$e \mapsto \pi(e, e)$ は、$A'$ を $A'_0$ に短縮します。 s-m-n 定理とパディングにより、Oracle プログラム $f(z)$ がその入力を無視して $\varphi^A_{\pi_1(z)}(\pi_2(z))$ を計算するように、$f$ を単射的に計算可能とします。続いて$f(z) \in A' \iff z \in A'_0$。
:::

::: solution exr:ahier-tot-jump
$\mathrm{Tot}$ は $\Delta_3$ なので、$\mathrm{Tot} \le_T \emptyset''$ by @thm:ahier-post。また、$\overline{\emptyset''}$ は $\Pi_2$ なので、@thm:ahier-tot によって $\overline{\emptyset''} \le_m \mathrm{Tot}$、@prop:ahier-preorder によって $\emptyset'' \le_T \mathrm{Tot}$ になります。
:::

::: solution exr:ahier-two-changes
推測が少なくとも 1 回変更された $x$ は c.e. を形成します。 $C$ を設定し、2 つの変更があるものは c.e. $D$、$A = C \setminus D$を設定します。逆に、$C_s$ と $D_s$ を、$C$ と $D$ のプログラムが $s$ ステップ内で停止する番号とします。 $g(x, 0) = 0$ を入力し、$s \ge 1$ の場合は、$x \in C_{s - 1} \setminus D_{s - 1}$ のときに $g(x, s) = 1$ を正確に入力します。推測は最大 2 回変更され、制限は $\chi_{C \setminus D}(x)$ です。つまり、$A$は、@thm:ahier-limitによる$\Delta_2$になります。
:::

::: solution exr:ahier-low
$A$ が決定可能な場合は、$A' \equiv_T \emptyset'$ by @prop:ahier-jump-monotone。 $A$ が低い場合は $A \le_T A' \le_T \emptyset'$、したがって $A$ は $\Delta_2$ になります。 $\emptyset'$ が低い場合、$\emptyset'' \le_T \emptyset'$ は @thm:ahier-jump と矛盾します。
:::

::: solution exr:ahier-limit-direct
リレーション $Q(x, s) \iff \exists t \ge s \, g(x, t) \ne g(x, s)$ は $\Sigma_1$ であるため、ペアリング関数を介して @exr:rice-k-complete により、計算可能な $f$ の $Q(x, s) \iff f(x, s) \in K$ になります。 $f(x, s) \in K$ が $s = 0, 1, 2, \dots$ であるかどうかを尋ね、最初の「いいえ」で $g(x, s)$ を出力します。このような $s$ が存在し、$g(x, s)$ が限界 $\chi_A(x)$ になります。
:::

::: solution exr:ahier-kleene1943
$U_1(e, x) \iff x \in W_e$ と $U_{n + 1}(e, x) \iff \exists y \, \neg U_n(e, \pi(x, y))$ とします。帰納法により、$U_n$ は $\Sigma_n$ となり、$\Sigma_n$ セットをリストします。 $x \in B \iff \exists y \, P(x, y)$ と $\Pi_n$ の $P$ の場合、$\{ \pi(x, y) : P(x, y) \}$ の補数は、一部の $e$ では $\{ z : U_n(e, z) \}$、その後は $x \in B \iff U_{n + 1}(e, x)$ になります。 $\{ x : \neg U_n(x, x) \} = \{ x : U_n(e, x) \}$の場合は$U_n(e, e) \iff \neg U_n(e, e)$。
:::

::: solution exr:ahier-shoenfield1959
@thm:ahier-limit の証明は相対化されます。$A \le_T B'$ の場合、$B'$ を $\{ d < s : \varphi^B_d(d) \text{ halts within } s \text{ steps} \}$ で近似します。逆に、@exr:ahier-limit-direct の質問は c.e. です。 $B$ なので、$B'$ は @thm:ahier-jump で答えます。最後の主張では、$B = \emptyset'$ をとり、関数についても同じ証明によって合計 $g \le_T \emptyset'$ を $\lim_t h(x, s, t)$ として書きます。
:::

::: solution exr:ahier-compute
1. $500$ の予想の $450$ は、ステージ $100000$ で $1$ に到達します。 $418$ は 1 回変化し、ステージ $0$ から $32$ は $1$ になります。最後の変更はステージ $749$ です。
2. $P_{374} = \mathrm{dec}(1, 0), \mathrm{dec}(0, 1)$。 2 ステップの各ラウンドで、$R_1$ が $1$ ずつ低下します。 $374$ がラウンドした後、$\mathrm{dec}(1, 0)$ は $0$ にジャンプして停止します: $2 \cdot 374 + 1 = 749$ ステップ。
3. $P_{1298}$ の場合、$60$ までの $30$ 奇数ステージでは $1$ と推測され、$60$ は変化します。 `Three` の場合、ステージ $1$、$2$、$3$ では $1$ となり、ステージ $20$ までは $2$ が変化します。
:::

::: solution exr:ahier-lean
```lean
open Nat.Partrec in
example : REPred (fun c : Code => (c.eval 0).Dom) ∧
    ¬ComputablePred (fun c : Code => (c.eval 0).Dom) :=
  ⟨ComputablePred.halting_problem_re 0, ComputablePred.halting_problem 0⟩
```
これは、Mathlib のコードの場合、$\{ e : \varphi_e(0) \downarrow \}$ の類似物であり、出力 $7$ のない、@exr:ahier-place の縮小 $h$ によって $\Sigma_1$ 完全になります。
:::
