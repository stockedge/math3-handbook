---
title: 演習
---

これらの演習では、$M$ は ZFC の可算推移モデルです。

::: exercise exr:pcar-finite {level=1}
$\mathbb{P}$ を、長さが $3$ 以下の 0 と 1 のすべてのシーケンスのポーズセットとし、シーケンスが長いほど強力になります。

1. 最大のアンチチェーンのサイズはどれくらいですか?どの無限基数 $\theta$ に対して、$\mathbb{P}$ には $\theta$-cc がありますか?
2. $\mathbb{Q}$ を $\omega$-cc の任意のポーズセットとします。各条件に拡張子 $q$ があり、$q$ のすべての拡張子がペアごとに互換性があることを示します。
3. $\mathbb{Q} \in M$ の $M$ に $\omega$-cc がある場合、$M$ 上の $\mathbb{Q}$ の各汎用フィルターが $M$ にあることを示します。
:::

::: exercise exr:pcar-closed-antichain {level=1}
$\mathbb{P}$ を原子のない $\sigma$ が閉じたポセットとする。 $\mathbb{P}$ にサイズ $2^{\aleph_0}$ のアンチチェーンがあることを示します。 (0 と 1 の有限シーケンス $s$ に対する条件 $p_s$ を構築します。) アトムのない $\sigma$ で閉じたポーズセットには ccc がないことが結論付けられます。
:::

::: exercise exr:pcar-powers {level=1}
$M[G]$ を、GCH のモデル $M$ に対する @ex:pcar-aleph-three の拡張とする。 $M[G]$ で $2^{\aleph_1}$、$2^{\aleph_2}$、$2^{\aleph_3}$ を見つけます。 $M[G]$ の $2^\mu = \mu^+$ を満たす無限基数 $\mu$ と $\mu \le \aleph_4$ はどれですか?
:::

::: exercise exr:pcar-countable-product {level=1}
$\mathbb{P}, \mathbb{Q} \in M$ を可算の原子のないポセットとし、$G \times H$ を $M$ 上の $\mathbb{P} \times \mathbb{Q}$ 上のジェネリックとする。 $\mathbb{P} \times \mathbb{Q}$ に ccc があること、および $M$ よりもコーエンの実際の $c$ の $M[G][H] = M[c]$ があることを示します。
:::

::: exercise exr:pcar-theta-necessary {level=2}
$2^{\aleph_0} \ge \aleph_2$ にしましょう。 $x \in 2^\omega$ の場合は $A_x = \{x \restriction n : n < \omega\}$ にします。これらの可算集合のうち 3 つが Δ システムを形成しないことを示してください。したがって、@thm:pcar-delta-system の条件 $|\alpha|^{<\kappa} < \theta$ は、$\kappa = \omega_1$ および $\theta = \omega_2$ では省略できません。
:::

::: exercise exr:pcar-suslin-branch {level=2}
$\mathbb{P} \in M$ を $M$ で $\sigma$ で閉じたものとし、$T \in M$ を $M$ で可算レベルを持つ高さ $\omega_1$ のツリーとし、$T$ が $M$ で最終分岐を持たないものとします。 $M$ 上の $\mathbb{P}$ 上の $G$ ジェネリックに対して、$T$ には $M[G]$ に cofinal 分岐がないことを示します。したがって、$M$ の Suslin ツリーは、$M[G]$ に数えられない分岐を取得しません。 ($p$ が $\dot{b}$ が cofinal ブランチであることを強制法するとします。各 $q \le p$ には、同じレベルの異なるノードを $\dot{b}$ に強制法する 2 つの拡張機能があることを示します。次に、@exr:pcar-closed-antichain のアイデアを使用します。)
:::

::: exercise exr:pcar-sigma-stationary {level=2}
$\mathbb{P}$ を $M$ 内の $\sigma$ で閉じたものとし、$S \in M$ を $M$ 内の $\omega_1$ の定常サブセットとする。基本サブモデルを使用せずに、$S$ が $M[G]$ 内で静止していることを示します。このために、$p$ は、$\dot{C}$ が $\check{\omega}_1$ のクラブであることを強制法します。 $p$ の下に減少シーケンス $(p_\alpha)_{\alpha < \omega_1}$ を構築し、各制限 $\alpha > 0$ が $p_\alpha \Vdash \check{\gamma}_\alpha \in \dot{C}$ になるように、順序数の増加連続シーケンス $(\gamma_\alpha)_{\alpha < \omega_1}$ を構築します。
:::

::: exercise exr:pcar-chain-union {level=2}
$M$ の順順序数のセットは、可算極限順順序数です。その中で共同最終となる枢機卿 $\delta_0 < \delta_1 < \dots$ または $M$ を選択します。 $M_0 = M$ とし、$M_{n + 1} = M_n[G_n]$ とします。ここで、$G_n$ は、$M_n$ ではなく $\operatorname{Fn}(\omega, \delta_n)$ での汎用です。 $M$ の汎用拡張 $M[H]$ には、すべての $M_n$ の和集合が含まれていないことを示します。
:::

::: exercise exr:pcar-no-amalgam {level=2}
$M$ と同じ順序数を持つ ZFC の推移モデル $N$ に両方が含まれないように、$M$ 上でコーエン実数 $c$ および $d$ を構築します。 ($z \subseteq \omega$ に、タイプが $M$ にない最小順序である $\omega$ の整った順序をコード化させます。$c$ が 1 つのブロックの場所で密な集合を満たし、そこで $d$ がゼロになり、役割を交換します。各ブロックの終わりをマークし、そこに $z$ の次の桁を書き込みます。)
:::

::: exercise exr:pcar-cohen-knaster {level=2}
1. $C$ の各有限サブセットが共通の拡張子を持つ場合、条件のセット $C$ は *中央に配置*されます。可算多くの中心セットの和集合であるポーズセットが Knaster プロパティを持つことを示します。
2. このようにして、$\operatorname{Fn}(\omega, 2)$ に Knaster プロパティがあることを示します。
3. 同様に、Δ系の補題を使わずに、$\operatorname{Fn}(2^\omega, 2)$ がそれを持っていることを示します。 ($2^\omega$ の有限の多くの異なる点には、ペアごとに互いに素な近傍 $N_s$ があります。ここで、$N_s$ は、$s$ で始まる $x$ のセットです。)
:::

::: exercise exr:pcar-collapse-cohen {level=2}
$G$ を $M$ ではなく $\operatorname{Fn}(\omega, \omega_1)^M$ で汎用とし、$g = \bigcup G$ とします。それぞれの順序数 $\alpha < \omega_1^M$ は、$k < \omega$ を含む $\omega \cdot \xi + k$ になります。この $k$ が $\alpha = g(n)$ に対して偶数であれば $c(n) = 0$、奇数であれば $c(n) = 1$ とします。 $c$ が $M$ に対する Cohen 実数であることを示します。 $M[c] = M[G]$ですか？
:::

::: exercise exr:pcar-levy-homogeneous {level=2}
$\kappa$ を通常の無限基数とし、$\theta > \kappa$ とします。 $\operatorname{Col}(\kappa, {<}\theta)$ が弱均質であることを示します (@def:fpos-homogeneous)。 (列を移動します。)
:::

::: exercise exr:pcar-least-theta {level=3 source=erdostarski1943}
$\mathbb{P}$ をポセットとし、$s(\mathbb{P})$ をサイズ $\theta$ を持つアンチチェーンが存在しない最小基数 $\theta$ とします。 $s(\mathbb{P})$ が無限大であると仮定します。それが規則的であり、数えられないことを示します。 $p \in \mathbb{P}$ の場合、$s(p)$ をすべての $q \le p$ のポーズセットと同じ番号にします。すべての $q \le p$ に対して $s(q) = s(p)$ の場合は、$p$ *安定* を呼び出します。

1. 安定した条件が密であることを示します。 $W$ を安定した状態の最大アンチチェーンとする。
2. $s = s(\mathbb{P})$ を単数または $\omega$ とします。ある $p \in W$ に対して $s(p) = s$ があるとします。 $p$ の下にサイズ $s$ のアンチチェーンを構築します。
3. すべての $p \in W$ が $s(p) < s$ であるとします。 $s = \omega$の場合、矛盾を見つけます。 $s$ が単数の場合、これらの数値の上限が $s$ であることを示し、サイズ $s$ のアンチチェーンを再度構築します。
:::

::: exercise exr:pcar-shooting-complement {level=3}
$S \in M$ を、$S$ と $\omega_1 \setminus S$ が $M$ 内で静止するようなものとし、$G$ を $M$ 上の $\mathbb{C}_S^M$ 上でジェネリックなものとします。

1. $X$ を $\mathbb{P} = \mathbb{C}_S$ の @def:pcar-proper と同じにし、$\delta_X \notin S$ とします。 $X$ にはマスター条件がないことを直接示します。
2. $M$ の各静止集合 $S' \subseteq S$ が $M[G]$ で静止していることを示します。
3. $S' \cap S$ が $M$ で静止している場合に限り、セット $S' \in M$、$S' \subseteq \omega_1$ は $M[G]$ で静止していると結論付けます。
:::

::: exercise exr:pcar-sigma-size {level=3}
CH と仮定します。 $\mathbb{P}$ をサイズ $\aleph_1$ の原子のない $\sigma$ で閉じたポセットとする。 $\operatorname{RO}(\mathbb{P})$ が $\operatorname{RO}(\operatorname{Fn}(\omega_1, 2, \omega_1))$ と同型であることを示します。 ($\mathbb{T}$ を $\beta$ から $\omega_1$ までのすべての関数のセットとし、$\beta < \omega_1$ は $0$ またはより強力な関数を持つ後継の順序数です。高密度の埋め込み $i: \mathbb{T} \to \mathbb{P}$ を構築します。$\mathbb{P} = \{p_\alpha : \alpha < \omega_1\}$ とし、$i(s)$ と $\operatorname{dom}(s) = \alpha + 1$ のそれぞれが以下になるように注意してください。 $p_\alpha$ またはそれと互換性がありません。) CH はどこに必要ですか?
:::

::: exercise exr:pcar-not-proper {level=4 source=fengjech1998}
この演習では、$\omega_1$ の静止サブセットを破壊しないポーズセットが得られますが、これは適切ではありません。 $T$ と $T'$ を $\{\delta < \omega_2 : \operatorname{cf} \delta = \omega\}$ の素の定常サブセットとする。このようなセットは [@jech2003, Chapter 8] によって存在します。 $\mathbb{P}$ を、最大の要素を持つすべての可算閉集合 $c \subseteq T$ と $\emptyset$ を末尾拡張順に並べた集合とします。

1. $\{c : \max c > \beta\}$ が各 $\beta < \omega_2$ に対して密であることを示します。
2. $\theta$ を大きくします。 $T, \mathbb{P} \in N$、$\omega_1 \subseteq N$、$\delta = N \cap \omega_2 \in T'$ を持つサイズ $\aleph_1$ の $N \preccurlyeq H(\theta)$ があることを示します。 $T, \mathbb{P} \in X$ と $\sup(X \cap \omega_2) = \delta$ で可算な $X \preccurlyeq N$ を考えます。 $X$ にはマスター条件がないことを示します。
3. $S \subseteq \omega_1$ を静止させ、$p$ で $\dot{C}$ が $\check{\omega}_1$ のクラブであることを強制法します。パート 2 と同様に $N$ を考えますが、$\delta \in T$ と $p$ を使用し、$N$ には十分な $\dot{C}$ を使用します。 $N$ は、可算 $X_\xi \preccurlyeq N$ と $\xi < \omega_1$ および $\sup(X_0 \cap \omega_2) = \delta$ の連続増加チェーンの和集合として記述します。 $X_\xi \cap \omega_1 = \xi$ を持つ $\xi \in S$ を検索し、この $X_\xi$ のマスター条件を構築します。
4. $\mathbb{P}$ は $\omega_1$ と $\omega_1$ のすべての定常サブセットを保存しており、それは適切ではないと結論付けます。
:::

::: exercise exr:pcar-seven {level=2 compute=true}
$\mathcal{F}$ を、3 つの要素を持つ $\{0, \dots, 6\}$ の 35 個のサブセットすべてのファミリーとします。ルートの考えられるサイズごとに、最初は手動で、次にプログラムを使用して、$\mathcal{F}$ の最大の Δ システムを見つけます。 @alg:pcar-delta は最大のものを見つけますか?
:::

::: exercise exr:pcar-lean {level=2 lean=true}
$\theta = \omega_1$ および可算順序数 $\alpha$ の場合、@thm:pcar-cc の証明の集合 $U$ は、可算多数の可算集合の和集合です。 Mathlib を使用したLeanで、そのような集合 $U \subseteq \omega_1$ には $\omega_1$ に上限があることを証明します。 Mathlib は順序数 $\omega_1$ に対して `Ordinal.omega 1` を書き込みます。
:::

## それについて話してください

- 2人の友人は同意しません。ある人は、「崩壊後の$\omega_2^M$は真の$\omega_1$である」と言います。もう 1 つは、$M$ は可算であるため、$\omega_1^M$ は決して不可算ではなかったと言っています。あなたなら彼らに何と言うでしょうか？
- *教えてください。* @fig:pcar-spectrum の 2 行を使用して、連鎖条件が大きな基数を保護し、閉包条件が小さな基数を保護する理由を説明してください。
- チェーン条件がポーズセットのみに関するものではなく、モデルとポーズセットのペアに関するステートメントであるのはなぜですか?
- プロジェクト: 部分関数の 3 つのポーズセットを選択し、それぞれに対して $M$ の基数の行、ギャップ、および $M[G]$ の名前を、最初は GCH の下に、次に $2^{\aleph_0} = \aleph_5$ に描画します。
