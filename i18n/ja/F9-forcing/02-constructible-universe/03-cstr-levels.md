---
title: Lの段階
---

階層 $V_\alpha$ は冪集合を繰り返します。代わりに、定義可能な冪集合を繰り返します。最初の段階は、
$$ L_0 = \emptyset, \quad L_1 = \{0\}, \quad L_2 = \{0, 1\}, \quad L_3 = \{0, 1, \{1\}, 2\} , $$
そしてそれらは有限かつ推移的です。したがって、@prop:cstr-def-finite によって何も失われません。$L_4$ には $2^4 = 16$ 要素があり、$L_5$ には $2^{16} = 65536$ があります。これまでのところ、2 つの階層は同等です。

::: definition def:cstr-l (構築可能な宇宙)
順序数の再帰によって定義します
$$ L_0 = \emptyset, \qquad L_{\alpha + 1} = \operatorname{Def}(L_\alpha), \qquad L_\lambda = \bigcup_{\alpha < \lambda} L_\alpha \ \text{ for a limit ordinal } \lambda . $$
**構築可能なユニバース**はクラス $\mathbf{L} = \bigcup_{\alpha \in \mathbf{Ord}} L_\alpha$ です。 $\mathbf{L}$ のセットは、ゲーデルの意味で *構築可能* と呼ばれます。
:::

ジオメトリには、ローカルに閉じたセットの和集合に関する構築可能なセットという別の概念がありますが、これはこれとは関係がありません。この巻では、この言葉は常に「$\mathbf{L}$内」を意味します。

$x \in \mathbf{L}$ の *構築順序* は、$x \in L_{\alpha + 1}$ を持つ最小の $\alpha$ です。制限ステージは結合であるため、$x \in L_\beta$ を持つ最小の $\beta$ は常に後続になります。

@fig:cstr-two-cones は 2 つの階層を比較します。

::: figure fig:cstr-two-cones {fig=f9-cstr-two-cones width=0.8}
順順序数の同じ軸上の $\mathbf{V}$ の円錐と $\mathbf{L}$ の円錐。 $\omega$ までのステージは一致します。 $\omega$ の上のステージ $L_\alpha$ は $V_\alpha$ の一部です。どちらにも同じ順序数が含まれています。 2 つの円錐が等しい可能性があります。
:::

::: proposition prop:cstr-levels (ステージのプロパティ)
ZF は、すべての順序数 $\alpha$ および $\beta$ について次のことを証明します。

1. $L_\alpha$ は推移的であり、$\beta \le \alpha$ の場合は $L_\beta \subseteq L_\alpha$ です。
2. $L_\alpha \cap \mathbf{Ord} = \alpha$、$L_\alpha$、$\alpha$ は $L_{\alpha + 1}$ の要素です。
3. 各 $n \le \omega$ の $L_\alpha \subseteq V_\alpha$、および $L_n = V_n$。
4. 無限の $\alpha$ ごとに $|L_\alpha| = |\alpha|$。
:::

::: proof
*パート 1.* $\alpha$ では誘導を使用します。ケース$\alpha = 0$はクリアです。 $L_\alpha$ が推移的である場合、@prop:cstr-def-basic のパート 4 により、$L_\alpha \subseteq \operatorname{Def}(L_\alpha) = L_{\alpha + 1}$ および $L_{\alpha + 1}$ は推移的になります。 $\beta \le \alpha$ を含むステージ $L_\beta$ は、$L_\alpha$ のサブセットであるため、$L_{\alpha + 1}$ のサブセットでもあります。極限 $\lambda$ の場合、セット $L_\lambda$ は推移的なセットの和集合であるため、推移的であり、初期の各ステージが含まれます。

*その 2.* $L_\alpha \cap \mathbf{Ord} = \alpha$ を帰納法で示します。これは $0$ では明らかであり、ユニオンを経由します。それが $\alpha$ に当てはまるとします。順序数 $\gamma \in L_{\alpha + 1}$ は、$L_\alpha$ のサブセットです。その要素は順序数であるため、$\gamma \subseteq \alpha$ および $\gamma \le \alpha$ となります。これにより、$L_{\alpha + 1} \cap \mathbf{Ord} \subseteq \alpha + 1$ が得られます。他の包含には $\alpha \subseteq L_\alpha \subseteq L_{\alpha + 1}$ があり、$\alpha \in L_{\alpha + 1}$ を表示する必要があります。 「$x$ は順序数」の式は $\Delta_0$ (@prop:absm-basic-notions) であり、$L_\alpha$ は推移的です。それで
$$ \alpha = \{x \in L_\alpha : (L_\alpha, \in) \models x \text{ is an ordinal}\} \in \operatorname{Def}(L_\alpha) . $$
また、@prop:cstr-def-basic のパート 1 による $L_\alpha \in \operatorname{Def}(L_\alpha)$。

*パート 3.* 最初のクレームは $\operatorname{Def}(L_\alpha) \subseteq \mathcal{P}(L_\alpha) \subseteq \mathcal{P}(V_\alpha)$ による帰納法です。 $n < \omega$ の場合、集合 $V_n$ は有限であり、$L_{n+1} = \operatorname{Def}(V_n) = \mathcal{P}(V_n) = V_{n+1}$ は @prop:cstr-def-finite によって決まります。結合により $L_\omega = V_\omega$ が得られます。

*パート 4.* パート 2 では、$\alpha \subseteq L_\alpha$、つまり $|\alpha| \le |L_\alpha|$ です。他の方向については、選択公理を使用しているため、最大 $|\alpha|$ のサイズの $|\alpha|$ セットの和集合のサイズが最大 $|\alpha|$ であるとは言えないかもしれません。固定レシピに基づいてマップを次々と構築します。

$\kappa = |\alpha|$ にしましょう。 $\kappa$ から $\alpha$ への全単射 $g$ を修正します。 @thm:crd-hessenberg により、$\kappa \times \kappa$ から $\kappa$ への全単射を修正しました。そこから、長さの再帰によって、$\kappa$ から $\kappa$ のすべての有限シーケンスのセットへのマップが得られます。 $\omega$ から数式のコードへのマップも @thm:zfc-ackermann で修正します。これらの選択肢の数は有限です。それらから、コードのペア $(\varphi, s)$ と $\kappa$ の値を持つ割り当て $s$ のセットへの $\kappa$ からのマップ $e$ を取得します。

*レシピ。* $f$ を $\kappa$ から集合 $A$ へのマップとする。次のように $\kappa$ に $f^+$ を定義します。 $e(\xi) = (\varphi, s)$にしましょう。おそらく $x_0$ を除く、$\varphi$ のすべての自由変数に $f \circ s$ が定義されている場合は、$f^+(\xi) = D(A, \varphi, f \circ s)$ とします。そうでない場合は、$f^+(\xi) = A$ にします。 $A$ の値を持つ各割り当ては、有限の値しか持たないため、一部の $s$ では $f \circ s$ になります。したがって、$f^+$ は $\kappa$ を $\operatorname{Def}(A)$ にマッピングします。

*再帰。* $1 \le \beta \le \alpha$ の $\kappa$ から $L_\beta$ へのマップ $f_\beta$ を定義します。それぞれの $\xi$ を $f_1(\xi) = 0$ とし、$f_{\beta + 1} = (f_\beta)^+$ とします。制限 $\lambda$ と番号 $\zeta < \kappa$ のペア $(\xi, \eta)$ の場合、$1 \le g(\xi) < \lambda$ の場合は $f_\lambda(\zeta) = f_{g(\xi)}(\eta)$、そうでない場合は $f_\lambda(\zeta) = 0$ とします。 $g$ は $\alpha$ 上にあるため、値 $g(\xi)$ には各 $\beta < \lambda$ が含まれるため、$f_\lambda$ は $L_\lambda$ 上にあります。どのステップも選択を行わないため、これは @thm:tfr-recursion と同様に再帰になります。これで、$f_\alpha$ は $\kappa$ を $L_\alpha$ にマッピングします。 $x \in L_\alpha$ を $f_\alpha(\xi) = x$ で最小の $\xi$ に送信すると、$\kappa$ にインジェクションが行われます。つまり$|L_\alpha| \le \kappa$。
:::

@fig:cstr-sizes は、$V_\alpha$ と $L_\alpha$ のサイズを比較します。

::: figure fig:cstr-sizes {fig=f9-cstr-sizes width=0.95}
$\omega$付近のステージのサイズ。上段が$V_\alpha$、下段が$L_\alpha$です。 $\omega$ までは同等です。その後、可算可能な $\alpha$ を含む各 $L_\alpha$ は可算可能になり、$V_{\omega + 1}$ にはすでに $2^{\aleph_0}$ 要素があります。数値 $\beth_{\omega_1}$ (@def:crd-beth) は、パワー セットの $\aleph_0$ ステップによる $\omega_1$ ステップから得られます。数えられない最初のステージ $L_\alpha$ は $L_{\omega_1}$ です。
:::

パート 4 では、数字以上のものを示します。 $x \in \mathbf{L}$ の場合、無限 $\alpha$ の場合は $x \subseteq L_\alpha$、順序数から $L_\alpha$ への全単射により、適切な順序の $x$ が得られます。したがって、ZF では、構成可能な各セットを適切に順序付けることができます。これをセクション 2.5 で使用します。

::: example ex:cstr-stages (セットはいつ登場しますか？)
パート 2 では、順序数 $\omega + 3$ は $L_{\omega + 4}$ にあり、$L_{\omega + 3}$ にはありません。

偶数の集合$E$は$L_\omega$の部分集合であり、無限大なので$L_\omega$には存在しません。 $L_{\omega + 1}$にあります。このためには、$V_\omega$ に関する公式が必要であり、$V_\omega$ が足し算について言えるのであれば、「$x = m + m$ を持つ自然数 $m$ がある」がその 1 つです。 $x = m + m$ は、$m + 1$、$f(0) = m$、$f(i + 1) = f(i) + 1$ ($i < m$、$f(m) = x$) のドメインを持つ関数 $f$ がある場合に正確に成立します。この $f$ は数値のペアの有限集合であるため、$V_\omega$ になります。

集合 $\{\omega, 5\}$ は $L_{\omega + 1}$ の有限サブセットであるため、$L_{\omega + 2}$ 内にあります。これは $L_\omega$ のサブセットではないため、$L_{\omega + 1}$ にはありません。
:::

## どの数値セットが最初に来るでしょうか?

$\mathfrak{N} = (\omega, 0, S, +, \cdot, <)$を演算の標準モデル(@def:pa-standard-model)とする。 $\omega$ のサブセットは、$\mathfrak{N}$ で定義できる場合、*算術* と呼ばれます。偶数と素数は算術演算です。プログラムが表現可能性定理 (@prop:inc-representability) に従って決定する各数値セットも同様です。

::: proposition prop:cstr-arithmetical (最初の新しいリアル)
1. セット $X \subseteq \omega$ は、算術的である場合に限り、$L_{\omega + 1}$ に含まれます。
2. $\mathrm{Tr} \subseteq \omega$ を算術の真の文のゲーデル数の集合とする。次に$\mathrm{Tr} \in L_{\omega + 2}$と$\mathrm{Tr} \notin L_{\omega + 1}$。
:::

パート 2 の証明は、このセクションの中で最も難しいものです。最初に読むときはスキップしても構いません。この章の残りの部分では、このステートメントのみを使用します。

::: proof
*パート 1、算術から集合まで。* $V_\omega$ の順序数は自然数であるため、集合 $\omega$ は $V_\omega$ に対して定義できます。合計は、@ex:cstr-stages の有限関数で定義できます。製品の場合は、$f(0) = 0$ および $f(i + 1) = f(i) + m$ を選択してください。したがって、$\mathfrak{N}$ に関する式では、$k = m + n$、$k = m \cdot n$、$k = S(m)$、$m < n$ の各ステートメントを $(V_\omega, \in)$ に関する式で置き換え、各量化子を $\omega$ でバインドできます。新しい式は、$V_\omega$ に対して同じ一連の数値を定義します。

*パート 1、集合から算術まで。* $\omega$ から $V_\omega$ (@thm:zfc-ackermann) へのアッカーマンの全単射 $d$ を使用します。ここで、$d(m) \in d(n)$ は、$n$ のビット $m$ が 1 の場合に正確に当てはまります。プログラムがこれを決定するため、関係は式 $\varepsilon(m, n)$ によって $\mathfrak{N}$ に定義できます。 $V_\omega$ に関する式 $\varphi$ では、$u \in v$ を $\varepsilon(u, v)$ に置き換えます。新しい式 $\varphi^*$ は、$n$ の $\mathfrak{N}$ に、$d(n)$ の $V_\omega$ の $\varphi$ の真理値を持ちます。パラメータ $p = d(k)$ は、定義可能な数値 $k$ になります。ここで、$\varphi$ が $V_\omega$ の上にセット $X \subseteq \omega$ を定義するようにします。 $n$という番号は、$c(0) = 0$、$c(n + 1) = c(n) + 2^{c(n)}$とセットでコードが$c(n)$となります。プログラムは $c$ を計算するため、そのグラフは $\mathfrak{N}$ で定義できます。すると、$c(n)$ に対して $\varphi^*$ が真であれば、$n \in X$ が正確に成り立ち、これが $\mathfrak{N}$ に関する式になります。

同じことがセット $Y \subseteq V_\omega$ にも当てはまります。要素のコードのセットが算術的である場合にのみ、セットは $L_{\omega + 1}$ になります。このためには、コードに $x \in V_\omega$ を送信する関数が必要です。 $x$ のコードは $\{x\} \cup \operatorname{TC}(x)$ 上の有限関数によって検出されるため、$V_\omega$ 上で定義できます。

*パート 2.* タルスキーの定理 (@thm:inc-tarski) により、$\mathrm{Tr}$ は算術的ではないため、パート 1 の $L_{\omega + 1}$ には含まれません。

一段階上を示しています。 $S_n$ を $(g, a)$ と $\mathfrak{N} \models \psi[a]$ のペアのセットとする。ここで、$g$ は、最大 $n$ の接続詞と量化子を含む数式 $\psi$ のゲーデル数であり、$a$ はその自由変数への数値の代入です。各 $S_n$ は $V_\omega$ のサブセットです。

*各 $S_n$ は $L_{\omega + 1}$ 内にあります。* $n$ では帰納法を使用します。 $n = 0$ の場合、式は項間の方程式と不等式であり、プログラムはその真理値を見つけます。したがって、$S_0$ は $V_\omega$ よりも定義可能です。数式で $V_\omega$ ではなく $S_n$ が定義されている場合、$S_{n+1}$ のものが得られます。たとえば、ある数値 $b$ が $(g', a') \in S_n$ を与える場合、$\exists v_i\, \psi$ という形式の数式 $g$ の $(g, a) \in S_{n+1}$ が成立します。ここで、$g'$ は $\psi$ のゲーデル数、$a'$ は、$\psi$ の自由変数に限定された、$v_i$ における値 $b$ を持つ $a$ です。他のケースも同様です。 $S_{n+1}$ の式は $S_n$ の式よりも長いため、すべての $n$ に対して $V_\omega$ を超える単一の式は得られません。

*$L_{\omega + 1}$ に関する 1 つの式。* 真理の法則は、式のペアがその部分のペアにどのように依存するかを示します。これらのルールが最大 $n$ の接続詞と数量詞を含む各式に適用され、$S$ にそのような式のペアのみが含まれる場合、セット $S \subseteq V_\omega$ は *$n$ までのルールに従います*。符号の数に関する帰納法により、$S_n$ は、$n$ までのルールに従う唯一のセットです。この条件のすべての量化子は $V_\omega$ 上で実行されます。ここで言及されているゲーデル数と集合 $S_0$ の関係はプログラムによって決定されるため、$L_{\omega + 1}$ の要素となります。それらと $V_\omega$ をパラメータとして受け取ります。それから
$$ t \in \mathrm{Tr} \iff \text{there are } n \in \omega \text{ and } S \text{ such that } S \text{ obeys the rules up to } n \text{ and } (t, \emptyset) \in S . $$
証明したように、$L_{\omega + 1}$ に対して変数 $S$ は各 $S_n$ を見つけます。したがって、この式は、$L_{\omega + 1}$ および $\mathrm{Tr} \in L_{\omega + 2}$ よりも $\mathrm{Tr}$ を定義します。
:::

@fig:cstr-arithmetic は、これらの数値セットが表示される場所を示します。

::: figure fig:cstr-arithmetic {fig=f9-cstr-arithmetic width=0.95}
最初の段階の自然数のセット。有限集合は $L_\omega$ に、算術集合は $L_{\omega + 1}$ に、真の文の集合 $\mathrm{Tr}$ は $L_{\omega + 2}$ に表示されます。その後も新しいセットが続々と登場していきます。
:::

$\omega + 1$ では、数式の量化子は有限のオブジェクトに及びます。 $\omega + 2$ では、それらは有限オブジェクトのセットにも及び、これらのセットの 1 つは、指定された長さまでの真実に関するすべての情報を保持できます。これは、新しいステージが追加されるたびに追加されるものです。つまり、前のステージを完成したオブジェクトとして見ることができます。

::: check chk:cstr-levels
1. $\{\omega + 1\}$ はどの段階で出現し、$(\omega, \omega) = \{\{\omega\}\}$ はどの段階で出現しますか?
2. なぜ $L_{\omega + 1}$ は可算であり、素数の無限集合である要素を持っているのでしょうか?
3. $L_{\omega + 1} = \operatorname{Def}(V_\omega)$ はその要素の任意の結合の下で閉じられていますか?
4. @prop:cstr-levels のパート 4 の証明はどこで有限個のオブジェクトを修正するのでしょうか?また、これが選択公理を使用しないのはなぜですか?
:::
