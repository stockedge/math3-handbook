---
title: L の実数
---

$\mathbf{V} = \mathbf{L}$ の場合、実数には書き留めることができる順序があります。どれくらい複雑ですか?このセクションでは、その数量詞を数えます。次に、それを使用して、測定不可能な単純なセットを構築します。このセクションは ZF で動作します。

## ステージをコード化するリアル

あるステージ $L_\delta$ に 2 つの実体 $x, y \in \mathbf{L}$ が出現し、ステージはどちらが小さいかを知っています。ステージは大規模なセットですが、可算ステージは 1 実数でコード化できます。

$\sigma$ を @thm:cstr-recognition の文とし、$\sigma^+$ を $\sigma$ と、次数 $<_{\mathbf{L}}$ の公式 $\vartheta$ に属する @prop:gchl-order-absolute の公理の有限リストとの論理積とします。実際の $z$ は、$\omega$ 上の関係をコーディングします。$z(\langle m, n \rangle) = 1$ の場合は $m \mathrel{E_z} n$ にします。構造 $(\omega, E_z)$ の集合論の固定公式には、$\omega$ に対する量化子のみがあります。したがって、「$(\omega, E_z) \models \varphi[i, j]$」は $z$ に関する算術ステートメントです。

::: theorem thm:dsdt-l-wellorder (シンプルな秩序)
1. $\mathcal{N} \cap \mathbf{L}$のセットは$\Sigma^1_2$となります。 $\mathcal{N} \cap \mathbf{L}$ 上のリレーション $x <_{\mathbf{L}} y$ は $\Sigma^1_2$ です。
2. $\mathbf{V} = \mathbf{L}$ の場合、$<_{\mathbf{L}}$ は、注文タイプ $\omega_1$ の $\mathcal{N}$ の $\Delta^1_2$ 整次順序です。
:::

::: proof
1. 次の特性を持つ実数 $z$ および $r$ と数値 $i$ および $j$ が存在する場合、$x <_{\mathbf{L}} y$ は正確に成り立つと主張します。

- (a) $\omega$ 上の関係 $E_z$ は十分に根拠があり拡張的であり、$\sigma^+$ は $(\omega, E_z)$ でも真です。
- (b) $r(0)$ は $E_z$ 要素のない要素であり、各 $k$ について、$r(k + 1)$ の $E_z$ 要素は $r(k)$ と $r(k)$ の要素です。
- (c) $(\omega, E_z)$ では、要素 $i$ および $j$ は $\omega$ から $\omega$ までの関数であり、$r(k)$ と $r(l)$ のペアは、$x(k) = l$ の場合は正確に $i$ にあり、$y(k) = l$ の場合は正確に $j$ にあります。
- (d) $(\omega, E_z) \models \vartheta[i, j]$。

*レベル。* 「十分に根拠のある」場合のみ、実数に対する量化子が必要です。すべての $w \in \mathcal{N}$ に対して、$w(n + 1) \mathrel{E_z} w(n)$ が false となるような $n$ が存在します。したがって、条件を合わせると $\Pi^1_1$ となり、$z$ と $r$ に量化子を付けると、$\Sigma^1_2$ になります。 $\mathcal{N} \cap \mathbf{L}$ の場合、$j$ と (d) を省略します。

*条件は十分です。* $\pi$ を $(\omega, E_z)$ の推移集合 (@thm:tfr-mostowski) への崩壊とします。 @thm:cstr-recognition により、このセットは $\delta$ の場合は $L_\delta$ になります。 (b) では $\pi(r(k)) = k$、(c) では $\pi(i) = x$ と $\pi(j) = y$ になります。したがって、$x, y \in L_\delta$、および $\vartheta^{L_\delta}(x, y)$ が成り立ちます。 @prop:gchl-order-absolute $x <_{\mathbf{L}} y$ による。

※条件が必要です※ $x <_{\mathbf{L}} y$ とします。私たちは $\mathbf{L}$ で作業しており、選択の公理が成り立ちます。 $\kappa$ を $x, y \in L_\kappa$ を持つ通常の不可算基数とします。 @prop:cstr-l-kappa のパート 2 により、文 $\sigma^+$ は $L_\kappa$ で true になります。 $X$ を、$x$、$y$、およびそれらの推移閉包のすべての要素を含む $L_\kappa$ の可算基本サブモデルとする。 @thm:gchl-condensationでは$X$の崩壊は$L_\delta$程度であり、$x$と$y$は動きません。ステージ $L_\delta$ は可算で無限です。 $\omega$ から $L_\delta$ への全単射は、$\in$ を $\omega$ 上のリレーション $E_z$ に戻します。これにより、$z$、$r$、$i$、$j$ となります。 (d) では、$L_\delta$ で @prop:gchl-order-absolute を使用します。ここで、$\sigma^+$ は true です。

2. @prop:gchl-order-basic では順調です。線形であるため、$x = y$ または $y <_{\mathbf{L}} x$ の場合、$x <_{\mathbf{L}} y$ は正確に false になります。したがって、補数も $\Sigma^1_2$ であり、関係は $\Delta^1_2$ です。パート 1 の証明により、各実際の $x$ は可算段階 $L_\delta$ にあります。 $x$ より前のすべての実数は $L_\delta$ にも含まれるため、数えられるほど多くしかありません。可算の初期セグメントを持つ不可算の整順序のタイプは $\omega_1$ です。
:::

これで $\Sigma^1_1$ が得られないのはなぜですか? 「十分な根拠がある」という言葉には、実数よりも数量詞が必要です。これがないと、$(\omega, E_z)$ は「順序数」が無限に減少する偽のステージになる可能性があり、そのような構造は実数について間違ったことを言う可能性があります。

## 動作が悪い単純なセット

::: proposition prop:dsdt-l-bad-set (測定不可能な単純な集合)
$\mathbf{V} = \mathbf{L}$ と仮定します。次に、測定不可能であり、Baire の特性を持たない $\Delta^1_2$ 集合 $A \subseteq \mathcal{C}$ があります。
:::

::: proof
$x \in \mathcal{C}$ および有限集合 $F \subseteq \omega$ の場合、$F$ 内のビットを変更した場合に $x + F$ を $x$ から取得するシーケンスとします。 2 つのシーケンスは、有限の箇所でのみ異なる場合は「同等」であるため、$x$ のクラスは $\{x + F : F \subseteq \omega \text{ finite}\}$ になります。 $A$ をクラスの $<_{\mathbf{L}}$ 最小要素のセットとする。

*レベル。* $F_0, F_1, \dots$ を $\omega$ の有限部分集合の計算可能なリストとする。それから
$$ x \in A \iff \text{for all } m \in \omega : \ \neg \, (x + F_m <_{\mathbf{L}} x) . $$ {#eq:dsdt-bad-set}
これは、$\Delta^1_2$ リレーションの前にある数値に対する量化子です。 @prop:dsdt-closure によって、$A$ は $\Delta^1_2$ になります。

*コピー。* 有限の $F$ の場合は、$A + F = \{x + F : x \in A\}$ とします。各クラスの要素が最小限であるため、これらの可算多くのセットは $\mathcal{C}$ をカバーします。これらは互いに素です。$x + F = x' + F'$ と $x, x' \in A$ の場合、$x$ と $x'$ は同等であるため、$x = x'$ と $F = F'$ になります。

*対策* マップ $x \mapsto x + F$ は、それぞれ十分な長さの基本セット $[s]$ を並べ替えます。したがって、$\mu$ が保存されます。 $A$ が測定可能である場合、すべてのセット $A + F$ は同じ測定値 $c$ を持ち、それらの合計は $1$ になります。しかし、無限に多くの等しい数 $c$ の合計は $0$ または無限になります。

*Category.* $A$ が Baire のプロパティを持っているとします。 $A$ がわずかな場合、すべてのコピーもわずかになり、$\mathcal{C}$ も同様になります。したがって、$A$ はわずかではなく、$[s] \setminus A$ がわずかであるような $s$ が存在します。 $k \ge \operatorname{len}(s)$ と $F = \{k\}$ にしましょう。マップ $x \mapsto x + F$ は、$[s]$ をそれ自体にマップします。つまり、$[s] \setminus (A + F)$も貧弱です。 $A$ と $A + F$ は素であるため、$[s]$ はこれら 2 つの貧弱なセットの和集合です。これは @thm:baire-category と矛盾します。
:::

このような集合は、各クラスから 1 つの点を選択するという選択公理からわかります。新しいのは、誰も選択する必要がなく、セットが分析セットの 1 レベル上にあるだけであることです。

したがって、@thm:dsdt-baire-property は ZFC で可能な最高の結果です。 ZF が一貫している場合は、$\mathbf{V} = \mathbf{L}$ (@cor:cstr-v-equals-l) の ZFC も一貫しています。したがって、ZF が一貫しているとしても、ZFC はすべての $\Delta^1_2$ セットが測定可能であること、またはそれらが Baire の性質を持っていることを証明するものではありません。

完璧なセット プロパティは 1 レベル早く失敗します。

::: proposition prop:dsdt-l-thin-set (ゲーデル)
$\mathbf{V} = \mathbf{L}$ と仮定します。次に、完全なサブセットを持たない無数の $\Pi^1_1$ セットが存在します。
:::

アイデア: 各要素が定義可能なステージ $L_\delta$ は、1 つの実数、つまり、その中で真である文のセットによってコード化できます。この実数は、この種の * 唯一の * コードであるため、量化子を選択する必要はありません。コードは数えられない $\Pi^1_1$ セットを形成します。コードの完璧なセットであれば、$\mathrm{WO}$ または @prop:dsdt-wo のセットが分析的になります。 @exr:dsdt-coanalytic-thin は段階的に証明します。

::: check chk:dsdt-reals-of-l
1. @thm:dsdt-l-wellorder の証明のどの部分が実際の $x \notin \mathbf{L}$ に対して失敗しますか?
2. @prop:dsdt-l-bad-set のセット $A$ には、各クラスの 1 つのポイントが含まれています。それは数えられるものですか？
3. 2 つの点が等しくない完全なセット $P \subseteq \mathcal{C}$ は存在しますか? $\mathbf{V} = \mathbf{L}$ は使用しないでください。
4. $M$ を ZFC および $\mathbf{V} = \mathbf{L}$ の可算推移モデルとし、$c$ を $M$ 上のコーエン実数とします。 $M[c]$ の $x <_{\mathbf{L}} y$ の $\Sigma^1_2$ 式を考えてみましょう。すべての実数には順序がありますか?
:::
