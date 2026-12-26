---
title: 決定可能だが実行不可能
---

実行の停止時間を制限する計算可能な関数はありません (@prop:halt-time-bound)。入力に境界があると、停止が決定可能になり、境界が単項の場合にのみ実行可能になります。

チューリング マシン $M$ を、その行をリストする $\{ 0, 1 \}$ 上のワード $\langle M \rangle$ でコード化します。決して到達しない状態の行は何も変化しないため、どのマシンも任意の長さのコードを持ちます。 $\{ 0, 1, \# \}$ を超えるワードは 1 シンボルあたり 2 ビットでコード化され、一定の係数によってのみ時間が変化します。 $\mathrm{bin}(t)$ はバイナリでは $t$ です。

::: definition def:pnp-bounded-halting (Bounded halting) {lean="none: the definition uses a coding of machines as words, which this library has not stated yet"}
**有界停止問題**はセットです
$$ \mathrm{BH} = \{ \langle M \rangle \# w \# 1^t : M \text{ halts on } w \text{ within } t \text{ steps} \} . $$
$\mathrm{BH}_2$ は、$1^t$ の代わりに $\mathrm{bin}(t)$ を備えた同じセットです。
:::

::: proposition prop:pnp-bounded-halting-decidable (Bounded halting) {lean="none: the proof needs bounded halting, which this library has not stated yet"}
$m$ を入力の長さとします。

1. テープが 3 本あるマシンは、$O(m^2)$ ステップで $\mathrm{BH}$ を決定するため、$\mathrm{BH} \in \mathrm{P}$ になります。
2. $\mathrm{BH}_2$は決められますが、$\mathrm{BH}_2 \notin \mathrm{P}$。
:::

::: proof
1. マシンは $w$ をテープ $2$ にコピーし、$M$ のテープを再生し、テープ $3$ 上の $M$ の状態を維持し、テープ $1$ 上の $1^t$ を介してポインタを移動します。 $M$ の各ステップについて、$O(m)$ ステップで $\langle M \rangle$ の行を検索し、テープ $2$ および $3$ で実行し、ポインタを進めます。ポインタがブロックから出る前に $M$ が停止した場合は $1$ が応答し、それ以外の場合は $0$ が応答します。シミュレートするステップは最大で $t \le m$ です。
2. ポインタの代わりのバイナリカウンタで$\mathrm{BH}_2$を決定します。マシン $D$ が多項式 $q$ に対して $q(m)$ に間に合うように $\mathrm{BH}_2$ を決定したとします。 $z(u) = u \# u \# 1 0^{|u|}$ とします。これは、$u$ によってコード化されたマシンが $2^{|u|}$ ステップ内の $u$ で停止するかどうかを尋ねます。 $u$ 上の $N$ に、長さが $3|u| + 3$ の $z(u)$ を書き込み、それに対して $D$ を実行します。 $N$ は、$D$ が $1$ に応答すると永久に実行され、$0$ に応答すると停止します。そのため、停止すると、多項式 $p$ に対して最大 $p(|u|)$ ステップかかります。 $N$ のコード $u$ を $p(|u|) < 2^{|u|}$ とします。 $D$ が $z(u)$ で $1$ に応答すると、$z(u) \in \mathrm{BH}_2$ と $N$ は $u$ で停止しますが、$N$ は永久に実行されます。 $D$ が $0$ に応答すると、$N$ は $p(|u|) < 2^{|u|}$ ステップ内の $u$ で停止するため、$z(u) \in \mathrm{BH}_2$ になります。どちらの場合も不可能です。
:::

その証明は、時計を使った @thm:halt-halting の対角線引数 (@fig:pnp-hierarchy) です。ハートマニスとスターンズは、独自の歩数をカウントするマシンを使用して、それを D14 [@hartmanis1965] の時間階層定理に変えました。

::: figure fig:pnp-hierarchy {fig=f5-pnp-hierarchy width=1.0}
$\mathrm{BH}_2 \notin \mathrm{P}$の証のマシン$N$、@fig:halt-diagonalとして描かれます。 $z(u)$ の $D$ の答えは両方とも、$N$ のコード $u$ で間違っています。
:::

P の外側のセットは人工的に見える必要はありません。 Presburger の算術演算は決定可能 (@thm:pa-presburger-complete) ですが、そのためのすべての決定手順は遅いです。

::: theorem thm:pnp-fischer-rabin (Fischer and Rabin, stated) {lean="none: the book states this result without a proof"}
$c > 0$ は、$\mathcal{L}_+$ (@def:pa-presburger) の文 $\sigma$ に対して $\mathfrak{N}_+ \models \sigma$ を決定するすべてのチューリング マシンが、すべての大きな $n$ [@fischer1974] に対して、長さ $n$ の文で $2^{2^{c n}}$ を超えるステップを実行するようなものです。
:::

## 推測する

C.E. set は、決定可能な関係で $y$ を要求します (@thm:cenum-equivalent-forms、フォーム 4)。 NP は短い $y$ と迅速なチェックを要求します。

::: definition def:pnp-np (NP)
$A \subseteq \{ 0, 1 \}^*$ の *検証者* は、多項式 $p$ を持つマシン $V$ です。多項式時間で単語のセット $x \# y$ を決定し、$|y| \le p(|x|)$ を持ついくつかの $y \in \{ 0, 1 \}^*$ に対して $V$ が $x \# y$ で $1$ に答えるときに、正確に $x \in A$ を決定します。 NP は検証器を含むセットのクラスであり、coNP はそれらの補体のクラスです。多項式時間で計算可能な関数 $f$ が $x \in A$ のとき、正確に $f(x) \in B$ を持つ場合は $A \le_p B$。すべての $A \in \mathrm{NP}$ に対する $A \le_p B$ の場合、セット $B \in \mathrm{NP}$ は *NP 完全* であり、coNP 完全セットも同様に定義されます。
:::

::: lean def:pnp-np
:::

::: proposition prop:pnp-np-sigma-one (NP is bounded $\Sigma_1$) {lean="none: the proof is long and is left to a later pass"}
$A \subseteq \{ 0, 1 \}^*$ の場合、これらは同等です。

1. $A \in \mathrm{NP}$。
2. 1 テープ マシン $M$ と、$|y| = p(|x|)$ を含む一部の $y$ の $p(|x|)$ ステップ内の $M$ が $x \# y$ で停止するときにちょうど $x \in A$ となるような多項式 $p$ があります。
:::

::: proof
(1 ⇒ 2) $V$ と $p_0$ を $A$ の検証者とします。 $1 b_1 \cdots 1 b_k\,0 0$ で始まり、その後に $0$ が続く、固定長の $p(|x|) \ge 2 p_0(|x|) + 2$ までの単語 $y'$ で証明書 $y = b_1 \cdots b_k$ をコーディングします。 $x \# y'$ 上の $M$ は、最大で $y'$ の $p_0(|x|) + 1$ ペアを読み取ります。何らかの $y$ のコードを保持している場合、$x \# y$ で $V$ を実行し、$V$ が $1$ に応答すると停止します。それ以外の場合、または $V$ が $0$ に応答した場合、永久に実行されます。 $M$ は、$y'$ のセル $2 p_0(|x|) + 2$ を超えて読み取ることはありません。そのため、@thm:pnp-multitape によって、十分に大きな多項式 $p$ は、そのステップを 1 つのテープに制限します。

(2 ⇒ 1) $|y| \ne p(|x|)$ の場合、$V(x, y)$ は $0$ と答えます。それ以外の場合は、$p(|x|)$ ステップのカウンターを使用して $x \# y$ で $M$ を実行し、$M$ が停止している場合は $1$ に応答します。
:::

::: check chk:pnp-feasible
1. $1^t \mapsto \mathrm{bin}(t)$ は多項式時間で計算できるのに、逆のマップは計算できないのはなぜですか?
2. $\mathrm{BH}_2 \notin \mathrm{P}$ という証明の中で、任意に長いコードがどこに使用されていますか?
3. パート 2 の証明は、停止問題が決定不可能であることを示していますか?
:::
