---
title: シュレーダー・バーンスタインの定理
---

$[0, 1]$ は $(0, 1)$ と同数ですか?閉区間にはさらに 2 つの点があり、全単射を見つけるのは簡単ではありません (@exr:card-closed-open-interval が 1 つを要求します)。ただし、包含 $(0, 1) \to [0, 1]$ と、$[0, 1]$ から $[\frac14, \frac34] \subseteq (0, 1)$ への関数 $x \mapsto \frac{x}{2} + \frac14$ の両方向への注入は簡単です。有限セットの場合、両方向の注入は要素の数が等しいことを意味します。このセクションの定理は、同じことがすべての集合に当てはまることを示しています。

## 定理

::: theorem thm:schroeder-bernstein (シュレーダー・バーンスタインの定理)
$A$と$B$をセットとします。単射関数 $f \colon A \to B$ と $g \colon B \to A$ がある場合は、$A \approx B$。シンボル内: $A \preceq B$ および $B \preceq A$ は $A \approx B$ を意味します。
:::

::: lean thm:schroeder-bernstein
:::

証明の考え方は、$A$ の一部に $f$ を使用し、残りの部分に $g$ の逆を使用することです。 $g$ の逆は $g(B)$ でのみ定義されるため、$A \setminus g(B)$ の要素は $f$ を使用する必要があります。 $x$ が $f$ を使用する場合、要素 $g(f(x))$ も $f$ を使用する必要があります。そうでない場合は、$x$ と同じ場所の $g^{-1}(g(f(x))) = f(x)$ に移動します。これにより、要素のチェーン全体で $f$ の使用が強制法され、証明ではこれらのチェーンが収集されます。

::: proof
再帰によって $A$ のサブセット $C_0, C_1, C_2, \dots$ を定義します。
$$ C_0 = A \setminus g(B), \qquad C_{n + 1} = g(f(C_n)) , $$
そして$C = \bigcup_{n \in \mathbb{N}} C_n$にしましょう。 $h \colon A \to B$ を次のように定義します
$$ h(x) = \begin{cases} f(x) & \text{if } x \in C, \\ g^{-1}(x) & \text{if } x \notin C. \end{cases} $$
ここで、$g^{-1}(x)$ は、$g(b) = x$ を持つ一意の $b \in B$ を意味します。 $x \notin C$ は $x \notin C_0$ を与えるため、$x \in g(B)$ が存在し、$g$ は単射的であるため一意です。したがって、$h$ は関数です。 $h$ が全単射であることを証明します。

単射語。 $x, y \in A$を$h(x) = h(y)$にしましょう。 $x, y \in C$なら$f(x) = f(y)$、つまり$x = y$。 $x, y \notin C$ の場合は $g^{-1}(x) = g^{-1}(y)$、$g$ を適用すると $x = y$ になります。 $x \in C$ と $y \notin C$ があるとします。次に、$f(x) = g^{-1}(y)$、つまり $y = g(f(x))$ です。一部の $n$ では $x \in C_n$ なので、$y \in g(f(C_n)) = C_{n + 1} \subseteq C$ となり、矛盾します。 $x \notin C$、$y \in C$のケースも同様です。

主観的。 $b \in B$ として、$A$ の要素 $g(b)$ を見てください。 $g(b) \notin C$の場合は$h(g(b)) = g^{-1}(g(b)) = b$。 $g(b) \in C$ の場合、一部の $n$ については $g(b) \in C_n$。ここでは、$g(b) \in g(B)$ と $C_0 = A \setminus g(B)$ なので、$n \neq 0$ です。つまり、$g(b) \in C_n = g(f(C_{n - 1}))$、つまり一部の $x \in C_{n - 1}$ では $g(b) = g(f(x))$ になります。 $g$ は単射なので $b = f(x)$、$x \in C$ なので $h(x) = f(x) = b$ となります。
:::

証明には選択はありません。集合 $C$ と関数 $h$ は規則によって与えられます。したがって、定理は選択公理なしでも成立します。

::: example ex:card-sb-shift (シフトの証拠)
$A = B = \mathbb{N}$ と $f(n) = g(n) = n + 1$ とします。どちらも単射的であり、恒等式はすでに 1 つでしたが、定理は全単射を与えます。証明は別の証明を構築します。ここでは$g(B) = \{1, 2, 3, \dots\}$なので、$C_0 = \{0\}$です。続いて$C_1 = g(f(\{0\})) = \{2\}$、$C_2 = \{4\}$、$C_n = \{2n\}$。したがって、$C$ は偶数のセットです。関数 $h$ は、偶数では $f$、奇数では $g^{-1}$ になります。
$$ h(x) = \begin{cases} x + 1 & \text{if } x \text{ is even}, \\ x - 1 & \text{if } x \text{ is odd}. \end{cases} $$
0 と 1、2 と 3、4 と 5 などを交換します。 @fig:schroeder-bernstein-chains は 2 つの注入と全単射 $h$ を描画します。
:::

::: figure fig:schroeder-bernstein-chains {fig=f1-schroeder-bernstein-chains width=1.0}
$\mathbb{N}$ 上の $f(n) = g(n) = n + 1$ の証明。 (a) $f$ の矢印は $A$ から $B$ に下がり、$g$ の矢印は $B$ から $A$ に上がります。カラーの $C$ の要素は、$g$ にヒットしない要素である $C_0 = \{0\}$ から始まり、$g \circ f$ に続きます。 (b) 全単射 $h$: $C$ では $f$ に続き、$C$ では逆に $g$ に続きます。
:::

## 定理の使用

定理を使用すると、2 つのセットが同じサイズであることを証明するには 2 つの注入で十分であり、多くの場合、注入の方が全単射よりも見つけやすいです。

::: example ex:card-closed-open (閉じた間隔と開いた間隔)
開口部の 2 つの注入、$(0, 1) \to [0, 1]$ と $[0, 1] \to (0, 1)$ により、@thm:schroeder-bernstein によって $[0, 1] \approx (0, 1)$ が得られます。 @ex:card-interval-line、$[0, 1] \approx \mathbb{R}$付き。同様に、複数の点を含む区間は $\mathbb{R}$ と等価です。
:::

::: example ex:card-reals-power-set (自然数の直線と部分集合)
$\mathbb{R} \approx \mathcal{P}(\mathbb{N})$ を示します。一方向では、@sec:diagonal-argument は $\{0, 1\}^{\mathbb{N}}$ から $[0, 1)$ に注入を行うため、@cor:card-power-nat-uncountable による $\mathcal{P}(\mathbb{N}) \preceq \mathbb{R}$ になります。逆方向では、各実数 $x$ を $\mathbb{Q}$ のサブセットであるセット $\{q \in \mathbb{Q} \mid q < x\}$ に送信します。 $x < y$ の場合、$x < q < y$ を伴う有理数 $q$ が存在し (N1、第 1 章で証明されています)、$q$ は $y$ の集合には含まれますが、$x$ の集合には含まれません。したがって、関数は単射関数であり、$\mathbb{R} \preceq \mathcal{P}(\mathbb{Q})$ になります。 $\mathbb{Q} \approx \mathbb{N}$ (@exr:card-equinumerous-power) 以来、ついに $\mathcal{P}(\mathbb{Q}) \approx \mathcal{P}(\mathbb{N})$ になりました。定理によれば、$\mathbb{R} \approx \mathcal{P}(\mathbb{N})$。
:::

::: example ex:card-pairs-sb (ペアリング式のないペア)
素因数分解の一意性により、関数 $n \mapsto (n, 0)$ は射出 $\mathbb{N} \to \mathbb{N} \times \mathbb{N}$、$(m, n) \mapsto 2^m 3^n$ は射出 $\mathbb{N} \times \mathbb{N} \to \mathbb{N}$ となります。したがって、@prop:card-pairingの公式を使わずに、定理により$\mathbb{N} \times \mathbb{N} \approx \mathbb{N}$となります。
:::

::: pitfall pit:card-sb-two-directions
定理では各方向に 1 回の注入が必要です。同じ方向に 2 回注射しても何も証明されません。インクルージョン $\mathbb{N} \to \mathbb{R}$ と関数 $n \mapsto -n$ は、$\mathbb{N}$ から $\mathbb{R}$ への 2 つの注入ですが、$\mathbb{N} \not\approx \mathbb{R}$ です。定理を適用する前に、両方の注入をそのドメインとコドメインとともに書き留めてください。
:::

::: pitfall pit:card-sb-inverse-domain
証明では、$g$ は全射である必要がないため、$g^{-1}(x)$ は全単射の逆ではありません。 $x \in g(B)$ に対してのみ定義されます。証明では、$g^{-1}(x)$ を使用する前に、各 $x \notin C$ が $g(B)$ 内にあることを確認する必要があり、$C_0 \subseteq C$ で確認します。
:::

::: check chk:card-sb
1. @ex:card-sb-shift で、$h(6)$ と $h(7)$ を計算します。
2. $A = B = \mathbb{N}$、$f(n) = 2n$、$g(n) = 2n$とします。 $C_0$、$C_1$、および $C_2$ を計算します。
3. $\mathbb{N}$ と $\mathbb{Z}$ の間で両方向に注入します。
:::
