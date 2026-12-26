---
title: 定理が語らないこと
---

「モノイダル圏では、すべてのアソシエーターの図が交換されます。」人々はこう言いますが、それは間違いです。 $\mathsf{Vect}_K(\mathbb{Z}/2, \omega)$ を @prop:mnct-z2 の符号で取り、同型オブジェクトが等しくなるようにそれを骨格化したと仮定します。 $T$ をオブジェクト $K_1$ とします。この場合、$(T \otimes T) \otimes T$ と $T \otimes (T \otimes T)$ は両方ともオブジェクト $T$ になります。アソシエーター $\alpha_{T, T, T}$ はマップ $T \to T$ であり、$1_T$ も同様です。 $K_1 \otimes K_1$ と $K_0$ および $K_0 \otimes K_1$、および $K_1 \otimes K_0$ と $K_1$ を $x \otimes y \mapsto xy$ で識別すると、$\alpha_{T, T, T}$ と $-1$ の乗算になります。したがって、$1 \neq -1$ と $K$ の場合、2 つの矢印は異なります。

これはコヒーレンス定理と矛盾しません。 2 つの単語 $(t \otimes t) \otimes t$ と $t \otimes (t \otimes t)$ は偶然同じ値を持ち、矢印は同じ単語間の 2 つの形式射の値ではありません。図は、別の方法で定理から離れることもできます。つまり、$\alpha$、$\lambda$、および $\rho$ から構築されていないマップが含まれています。

::: example ex:mlch-not-formal (正式ではない図)
$V$ を、少なくとも $2$ 次元の $K$ 空間とする。交換写像 $\sigma \colon V \otimes V \to V \otimes V$、$x \otimes y \mapsto y \otimes x$ は、公式で与えられる同型写像です。まだ $\sigma \neq 1$、$\sigma(e_1 \otimes e_2) = e_2 \otimes e_1$ なので。唯一の形式射 $a \otimes a \to a \otimes a$ は恒等式であるため、$\sigma$ は形式ではありません。 2 つの文字を交換し、形式射は順序を保ちます。交換マップには他の公理と別の定理が必要ですが、これは第 5 章の主題です。
:::

## 厳密ではない骨格

@ex:mlch-matrices では、有限次元空間の骨格は厳密でした。常にスケルトンを選択して、そのスケルトン上のテンソル積を厳密に結合させることはできますか?最初の反例は無限集合に関するものです。マクレーンの本にはジョン・イズベル [@maclane1998, Chapter VII] という名前が載っている。

$\mathcal{S}$ を、有限または可算なすべての集合のカテゴリのスケルトンとします。これには 1 つの無限オブジェクト $N$ があり、$N = \mathbb{N}$ を取ることができます。集合 $N \times N$ は可算で無限です。したがって、$\mathcal{S}$ では、$N$ とそれ自体との各積は、投影のいくつかの選択を伴って、再びオブジェクト $N$ になります。

::: proposition prop:mlch-isbell (イズベルの例)
$\mathcal{S}$ のプロダクトを選択します。すべてのオブジェクト $A$ および $B$ に対して、$A$ および $B$ への射影を持つオブジェクト $A \times B$ です。次に、$f, g, h \colon N \to N$ と $f \times (g \times h) \neq (f \times g) \times h$ のマップがあります。したがって、製品とアソシエーターの選択の余地はなく、$(\mathcal{S}, \times)$ は厳密なモノイド カテゴリです。
:::

::: proof
ここは$N \times N = N$。 $p, q \colon N \to N$ をこの積の選択された投影とします。 $f, g \colon N \to N$ の場合、$p \circ (f \times g) = f \circ p$ と $q \circ (f \times g) = g \circ q$ を含むマップは $f \times g \colon N \to N$ のみです。要素の各ペアは $N$ の要素に由来するため、マップ $p$ および $q$ は全射的です。

すべての $f$、$g$、$h$ が $f \times (g \times h) = (f \times g) \times h$ であるとします。 $p$で構成しています。左側は $f \circ p$、右側は $(f \times g) \circ p$ になります。 $p$は全射なので、$f = f \times g$。今度は$q$で作曲してみます。左側は $(g \times h) \circ q$、右側は $h \circ q$ になります。したがって、すべての $g$ および $h$ は $g \times h = h$ になります。すべての$f, g \colon N \to N$に$f = f \times g = g$を合わせてください。異なるマップ $N \to N$ があるため、これは false です。

$\alpha$ が恒等式である場合、その自然性は方程式 $f \times (g \times h) = (f \times g) \times h$ になります。したがって、$\alpha$ はいかなる選択のアイデンティティにもなり得ません。
:::

::: example ex:mlch-isbell-numbers (双方の意見が異なる一箇所)
全単射を選択します。各番号 $k + 1 \ge 1$ は、ちょうど 1 つのペア $(m, n)$ の $2^m (2n + 1)$ です。 $k = 2^m(2n + 1) - 1$ は $(m, n)$ のペアを表します。したがって、$0$ は $(0, 0)$、$1$ は $(1, 0)$、$2$ は $(0, 1)$ を表します。 $f(n) = n + 1$と$g(n) = 2n$としましょう。番号 $2$ は $(0, 1)$ を表し、$f \times g$ はこのペアを $(1, 2)$ に送信します。 $(1, 2)$の番号は$2 \cdot 5 - 1 = 9$です。ただし、$f(2) = 3$ と $g(2) = 4$ であるため、$f \times g$ は $f$ でも $g$ でもありません。 @fig:mlch-isbell の左半分はこのステップを示しています。

ここで、$h = 1$ を取り上げて、もう一度 $2$ という数字を見てください。 $f \times (g \times 1)$ の場合、$f$ を $0$ に適用し、$g \times 1$ を $1$ に適用します。番号 $1$ は $(1, 0)$ を表し、$g \times 1$ はこれを番号 $3$ を持つ $(2, 0)$ に送信します。したがって、$(1, 3)$、つまり数値 $13$ が得られます。 $(f \times g) \times 1$ の場合、$f \times g$ を $0$ に適用します。これは、$(0, 0)$ を表します。これにより、$(1, 0)$、番号 $1$ が得られます。 2 番目のエントリは $1$ のままです。したがって、$(1, 1)$、つまり数値 $5$ が得られます。
:::

::: figure fig:mlch-isbell {fig=f14-mlch-isbell width=0.95}
$f(n) = n + 1$ と $g(n) = 2n$ を使用した Isbell の例。左: 列 $m$ と行 $n$ の数字は、ペア $(m, n)$ を表し、それは $2^m(2n + 1) - 1$ です。マップ $f \times g$ は 1 列右に移動し、行を 2 倍にするため、$2$ を $9$ に送信します。右: $2$ 番号の $f$、$g$、$1$ の 2 つの製品。 1 つは $13$ を与え、もう 1 つは $5$ を与えます。
:::

## 厳格であると同時に骨格的である

2 番目の反例では、寸法 $1$ のスペースと 1 つの符号のみが必要です。 @thm:mlch-strictification により、カテゴリ $\mathsf{Vect}_K(\mathbb{Z}/2, \omega)$ は厳密なカテゴリに相当します。すべてのカテゴリが (@thm:eqv-skeleton) であるため、これは骨格的なものにも相当します。両方同時には多すぎます。

::: proposition prop:mlch-skeletal (厳格または骨格的)
$K$ を $2$ とは異なる特性のフィールドとし、$\omega$ を $\mathbb{Z}/2$ と @prop:mnct-z2 の $\omega(1, 1, 1) = -1$ の正規化された 3 共サイクルとする。したがって、$\mathsf{Vect}_K(\mathbb{Z}/2, \omega)$ は、厳密かつ骨格的なモノイド カテゴリとモノイド的に等価ではありません。
:::

::: proof
$(F, \varphi, \varphi_0)$ を、$\mathcal{C} = \mathsf{Vect}_K(\mathbb{Z}/2, \omega)$ から厳密な骨格範疇 $\mathcal{D}$ までのモノイド同値とする。 $\omega$ が @prop:mnct-z2 に対して共有境界であることを示します。

$m_{a, b} \colon K_a \otimes K_b \to K_{a + b}$ を同型 $x \otimes y \mapsto xy$ とします。 $\alpha^\omega$ の定義により、
$$ m_{a, b + c} \circ (1 \otimes m_{b, c}) \circ \alpha = \omega(a, b, c) \; m_{a + b, c} \circ (m_{a, b} \otimes 1) $$ {#eq:mlch-m-omega}
マップ $(K_a \otimes K_b) \otimes K_c \to K_{a + b + c}$ として。 $D_a = F(K_a)$を入れてください。同型 $\mu_{a, b} = F(m_{a, b}) \circ \varphi_{K_a, K_b}$ は、$D_a \otimes D_b$ から $D_{a + b}$ になります。 $\mathcal{D}$ はスケルトンなので、$D_a \otimes D_b = D_{a + b}$、$\mu_{a, b}$ は $D_{a + b}$ の自己同型です。関手 $F$ は完全かつ忠実であり、$K_{a + b}$ の準同型はスカラーです。つまり、$\mu_{a, b} = F(\beta(a, b) \cdot 1)$ は 1 つの $\beta(a, b) \in K^\times$ に相当します。 $D_a$ の準同型である $F(t \cdot 1)$ を $[t]$ と書きます。続いて$[s] \circ [t] = [st]$。

*スカラーは積を通過します。* $[t] \otimes 1 = [t]$ と $1 \otimes [t] = [t]$ は $D_a \otimes D_b = D_{a + b}$ の準同型であると主張します。 $t \cdot 1_{K_a}$ に対する $\varphi$ の自然性は次のようになります。
$$ \mu_{a, b} \circ ([t] \otimes 1) = F(m_{a, b} \circ (t \cdot 1)) \circ \varphi_{K_a, K_b} = [t] \circ \mu_{a, b} . $$
$D_{a + b}$ のすべての準同型は $[s]$ の形式を持つため、可換になります。 $\mu_{a, b}$ をキャンセルし、最初の請求を受け取ります。 2番目も同様に証明されます。

*$\beta$の方程式* $F$を@eq:mlch-m-omegaに適用し、マップ$\varphi$と合成します。 $\mathcal{D}$ の $\alpha = 1$ を使用した @def:mcc-monoidal-functor の最初の方程式、およびマップ $m$ の $\varphi$ の自然性、これを次のように変換します。
$$ \mu_{a, b + c} \circ (1 \otimes \mu_{b, c}) = [\omega(a, b, c)] \circ \mu_{a + b, c} \circ (\mu_{a, b} \otimes 1) . $$
主張によれば、これは$\beta(a, b + c) \, \beta(b, c) = \omega(a, b, c) \, \beta(a + b, c) \, \beta(a, b)$と書かれています。それで
$$ \omega(a, b, c) = \frac{\beta(b, c) \, \beta(a, b + c)}{\beta(a + b, c) \, \beta(a, b)} , $$
そしてこれは $\beta$ の境界です。 @prop:mnct-z2 により、$K$ の特性が $2$ でない場合、$\omega$ は共有境界ではありません。
:::

特性 $2$ には $-1 = 1$ があるため、$\omega$ は定数 $1$ となり矛盾はありません。 @ex:mlch-graded-strict の厳密範疇には、$T \otimes T$ と単位が 2 つの異なるオブジェクトとして含まれており、符号はそれらの間の同型写像 $\theta$ にありました。骨格的な圏にはそれが入る余地はありません。

::: pitfall pit:mlch-strict
「各モノイダル範疇は厳密である」は、等価性までにのみ当てはまります。モノイド等価性が維持されるステートメントを証明する場合は、$\mathcal{C}$ を厳密なカテゴリに置き換えることができます。特定のオブジェクトを含む特定のカテゴリが厳密であると想定することはできず、同時にそれを骨格にすることもできません。
:::

::: check chk:mlch-limits
1. @prop:mlch-isbell の証明で、有限集合のスケルトンに対して引数が機能しないのはなぜですか?
2. @ex:mlch-isbell-numbers の番号を使用します。 $(f \times g)(5)$ を見つけます。
3. @prop:mlch-skeletal の証明では、$\mathcal{D}$ が厳密であることはどこで使用され、骨格的であることはどこで使用されますか?
:::
