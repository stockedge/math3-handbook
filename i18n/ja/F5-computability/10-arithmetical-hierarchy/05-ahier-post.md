---
title: ポストの定理
---

前にもう 1 つの $\exists$ があると、オラクルのジャンプが 1 つかかります。

::: lemma lem:ahier-post-step (One level) {lean="none: the proof needs the jump theorem, which this library has not stated yet"}
$n \ge 0$ と $B \subseteq \mathbb{N}$ とします。以下は同等です。

1. $B$ は $\Sigma_{n + 1}$ です。
2. $B$ は c.e.です。一部の$\Pi_n$セットで。
3. $B$ は c.e.です。一部の$\Sigma_n$セットで。
:::

::: proof
($1 \Rightarrow 2$) $x \in B \iff \exists y \, P(x, y)$ と $P$ を $\Pi_n$ にします。設定された $C = \{ \pi(x, y) : P(x, y) \}$ は、@thm:ahier-closure のパート 1 により、$z \mapsto (\pi_1(z), \pi_2(z))$ に適用された $\Pi_n$ ($n = 0$ かどうかで決定可能) になります。オラクル $C$ を持つプログラムは、$\pi(x, y) \in C$ で $y$ を検索し、$B$ で正確に停止します。

($2 \Leftrightarrow 3$) セット c.e. $C$ では c.e. $\overline{C}$ (@prop:ahier-preorder) で、$C$ が $\Pi_n$ であるとき、$\overline{C}$ は正確に $\Sigma_n$ になります。

($2 \Rightarrow 1$) $B = W^C_e$ と $C$ を $\Pi_n$ にします。使用原理(@prop:ahier-use)により、
$$ x \in B \iff \exists t \, \exists \sigma \, \big( D(x, t, \sigma) \wedge \forall i < |\sigma| \, ((\sigma(i) = 1 \wedge i \in C) \vee (\sigma(i) = 0 \wedge i \notin C)) \big), $$
ここで、$\sigma$ は有限文字列上で実行され、$D(x, t, \sigma)$ は、$\sigma$ によって応答された $x$ での $e$ の実行が $t$ ステップ内で停止し、$|\sigma|$ 以下のみを尋ねることを示します。 @prop:ahier-useで決定可能です。左から右に、ランの長さを $t$ とし、@prop:ahier-use と同様に $\sigma$ を取得します。右から左に、2 番目の結合は $\sigma \subseteq C$ であるため、$D$ はオラクル $C$ で実行をチェックします。 $i \in C$ と $i \notin C$ は $\Sigma_{n + 1}$ になりました。 @thm:ahier-closure とは $B$ も同様です。
:::

::: theorem thm:ahier-post (Post's theorem) {lean="none: the proof needs the jump theorem, which this library has not stated yet"}
すべての $n \ge 0$:

1. $\emptyset^{(n + 1)}$ は $\Sigma_{n + 1}$ 完全です。
2. $B$ が c.e. である場合に限り、セット $B$ は $\Sigma_{n + 1}$ になります。 $\emptyset^{(n)}$で;
3. セット $B$ は、$B \le_T \emptyset^{(n)}$ の場合に限り、$\Delta_{n + 1}$ になります。
:::

::: proof
パーツ 1 と 2 を、$n$ の帰納法によって一緒に証明し、すべてのセット $B$ を一度に証明します。 $n$ を修正し、パート 1 が $n \ge 1$ の場合 $n - 1$ にも当てはまると仮定します。次に、$\emptyset^{(n)}$ は $\Sigma_n$ であり、すべての $\Sigma_n$ セット $C$ には $C \le_T \emptyset^{(n)}$ があります。 $n = 0$ の場合、両方の事実が成立し、$\Sigma_0$ が決定可能として読み取られます。

パート 2. $B$ が c.e. の場合$\emptyset^{(n)}$、$\Sigma_n$ セットの場合、$B$ は @lem:ahier-post-step による $\Sigma_{n + 1}$ になります。 $B$ が $\Sigma_{n + 1}$ の場合、$B$ は c.e. になります。一部の $\Sigma_n$ セットでは $C \le_T \emptyset^{(n)}$ であるため、c.e. @prop:ahier-preorder のパート 3 による $\emptyset^{(n)}$。

パート 1. $\emptyset^{(n + 1)}$ は c.e.です。 @thm:ahier-jump のパート 1 による $\emptyset^{(n)}$ なので、パート 2 による $\Sigma_{n + 1}$ になります。 $B$ が $\Sigma_{n + 1}$ の場合、$B$ は c.e. になります。パート 2 による $\emptyset^{(n)}$ と、@thm:ahier-jump のパート 3 により $B \le_1 \emptyset^{(n + 1)}$ が得られます。

パート 3. パート 2 により、$B$ と $\overline{B}$ がちょうど一致するとき、$B$ は $\Delta_{n + 1}$ になります。 $\emptyset^{(n)}$ の場合、つまり、$B \le_T \emptyset^{(n)}$ の場合、神託 (@sec:ahier-oracles) との補数定理によります。
:::

@fig:ahier-post は、各レベルに 2 つの矢印を描画します。

::: figure fig:ahier-post {fig=f5-ahier-post width=1.0}
ポストの定理、レベルごと。 $\Pi_n$ 関係の前にある $\exists$ は集合 c.e を与えます。 $\emptyset^{(n)}$ で、使用原則により $\Sigma_{n + 1}$ 関係に戻ります。
:::

::: theorem thm:ahier-proper (The hierarchy is proper) {lean="none: the proof needs Post's theorem, which this library has not stated yet"}
すべての $n \ge 1$ について、セット $\emptyset^{(n)}$ は $\Pi_n$ ではなく、$\Sigma_n$ になります。つまり、$\Delta_n \subsetneq \Sigma_n$、$\Sigma_n \neq \Pi_n$、$\Sigma_n \subsetneq \Sigma_{n + 1}$です。
:::

::: proof
$\emptyset^{(n)}$ は、@thm:ahier-post のパート 1 による $\Sigma_n$ です。 $\Pi_n$ だったら $\Delta_n$ になるので、@thm:ahier-post のパート 3 で $\emptyset^{(n)} \le_T \emptyset^{(n - 1)}$ になります。これは、$A = \emptyset^{(n - 1)}$ の @thm:ahier-jump のパート 2 と矛盾します。最後のクレームでは、$\overline{\emptyset^{(n)}}$ は $\Pi_n$ であるため、$\Sigma_{n + 1}$ となり、$\Sigma_n$ ではありません。
:::

現在、$\mathrm{Tot}$ は $\Sigma_2$ ではありません。そうでない場合、$\Pi_2$ セットである $\overline{\emptyset''}$ は、@thm:ahier-tot および @thm:ahier-closure のパート 1 による $\Sigma_2$ になります。同様に、$\mathrm{Fin}$ は $\Pi_2$ ではなく、$\mathrm{Cof}$ は $\Pi_3$ ではなく、$\overline{\mathrm{Tot}} \equiv_m \mathrm{Fin} \equiv_m \emptyset''$ ではありません。

::: check chk:ahier-post
1. ポストの定理より、$\mathrm{Tot} \le_T \emptyset''$? $\mathrm{Tot} \le_T \emptyset'$ですか？
2. @lem:ahier-post-step の証明において、なぜ $\sigma$ は答え「はい」だけでなく答え「いいえ」も記録しなければならないのですか?
3. $\emptyset''$ で計算可能なセットについて、@thm:ahier-post は $n = 2$ に対して何と言っていますか?
:::
