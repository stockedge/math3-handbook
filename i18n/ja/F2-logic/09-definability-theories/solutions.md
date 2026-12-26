---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:dfn-definable
1. 式 $\exists y \, (y < x \wedge \forall z \, (z < x \to z = y))$ は、ちょうど 1 つの要素が $x$ の下にあることを示しています。 $\{1\}$ を定義します。
2. セット $\{0\}$ は $x + x = x$ によって定義されます。セット $\{1\}$ はパラメーターなしでは定義できません。自己同型 $x \mapsto -x$ は $1$ を $-1$ にマップするため、@thm:dfn-automorphism によって、$1$ を含む定義可能なセットには $-1$ が含まれます。
3. 言語は可算であるため、数えられるほど多くの式があります (@lem:henk-formulas-countable)。定義可能な各要素 $a$ は、何らかの式 $\varphi(x)$ によって定義され、式はこのように最大 1 つの要素を定義します。したがって、定義可能な要素はせいぜい可算多くあり、不可算集合 $A$ には定義できない要素があります。
:::

::: answer chk:dfn-theories
1. いいえ。文 $\forall x \, (x = x)$ は各構造で真であるため、$\emptyset \models \forall x \, (x = x)$ になりますが、$\emptyset$ では真ではありません。集合 $\operatorname{Cn}(\emptyset)$ は、すべての $\mathcal{L}$ 構造で真となる $\mathcal{L}$ の文の集合です。
2. $\operatorname{Th}(\mathbb{Z}, <)$ は @prop:dfn-th-complete によって完了します。線形順序の理論はそうではありません。線形順序の理論は、$\exists x \, \forall y \, (x = y \vee x < y)$ もその否定も決定しません。
3. $T \subseteq T'$から$\operatorname{Cn}(T) \subseteq \operatorname{Cn}(T')$。 $T' \models \sigma$にしましょう。 $T \not\models \sigma$ の場合、完全性により $T \models \neg \sigma$ となるため、$T' \models \neg \sigma$ と $T'$ にはモデルがありません。つまり$T \models \sigma$。
:::

::: answer chk:dfn-categoricity
1. $0$ と $1$ の間には何もありません。密度公理 $\forall x \, \forall y \, (x < y \to \exists z \, (x < z \wedge z < y))$ は失敗します。
2. はい、@thm:dfn-cantor によります。どちらも$\mathrm{DLO}$の可算モデルです。
3. 構造は空ではない集合であり、2 つの集合間の全単射は同型です。したがって、同じ無限サイズの 2 つのモデルは同型です。文 $\forall x \, \forall y \, (x = y)$ は、要素が 1 つあるセットでは true、要素が 2 つあるセットでは false であるため、$T$ はそれもその否定も決定しません。失敗する仮説は、$T$ には有限モデルがないということです。
:::

::: answer chk:dfn-ef-games
1. ランクは$1 + \max(1, 2) = 3$です。
2. スポイラーが勝ちます。 $1$ ラウンドでは、彼は $L_3$ の中間点 $2$ をプレイします。 Duplicator が $L_2$ で $1$ に応答した場合、スポイラーは $2$ より下の $L_3$ で $1$ を再生し、$L_2$ には $1$ より下には何もありません。 Duplicator が $2$ に応答した場合、スポイラーは $L_3$ で $3$ を再生し、$L_2$ には $2$ を超えるものはありません。
3. 1 ラウンド後、マップ $\{(a, b)\}$ には 1 つのポイントがあります。条件 $a = a$、$b = b$ は成立し、$a < a$ と $b < b$ は両方とも失敗するため、部分同型です。
:::

::: answer chk:dfn-qe
1. $\mathrm{DLO}$ のモデルには最小要素がなく、$x$ と $z$ の小さい方の下に要素があります。したがって、式は $\neg \bot$ と同等になります。アルゴリズムでも同じことがわかります。$y$ には上限がないため、条件は残りません。
2. いいえ。式は $(0, 1)$ では false で、$(0, 2)$ では true です。 $x, y$ の原子式は、$x < y$、$y < x$、$x = y$、$x < x$、$y < y$、$x = x$、$y = y$ のいずれかであり、それぞれ $(0, 1)$ と $(0, 2)$ で同じ真理値を持ちます。したがって、量化子のない各式も同様です。
3. 偶数は $\exists y \, (y + y = x)$ で定義されます。 $2^k$ と $2^{k + 1}$ の間の差が大きくなるため、$2$ の累乗セットはどの時点からも周期的ではなくなります。 @prop:dfn-presburger-periodic では定義できません。
:::

::: answer chk:dfn-interpretations
1. $(a, b)$ と $a - b = -2$ のペア、つまり $(0, 2), (1, 3), (2, 4)$ などです。
2. 各複素数は、実数のちょうど 1 つのペア $(a, b)$ に対して $a + i b$ であるため、マップ $h$ は $\mathbb{R}^2$ に対して単射的です。
3. $\delta$ が $x_1 = x_1$ に等しく、@ex:dfn-z-in-n からの順序の式を使用すると、変換は次のようになります。
$$
\forall y_1 \, \forall y_2 \, \big( y_1 = y_1 \to \exists z_1 \, \exists z_2 \, ( z_1 = z_1 \wedge \exists w \, (\neg (w = w + w) \wedge y_1 + z_2 + w = y_2 + z_1) ) \big) 。
$$
:::

::: answer chk:dfn-ax-grothendieck
1. $a < b$ の場合は $a^3 < b^3$ となるため、マップは単射的になります。共通素因数のない $(p / q)^3 = 2$ と $p, q$ 整数を仮定します。すると、$p^3 = 2 q^3$なので、$p$は偶数、$8$は$2 q^3$を割って、$q$は偶数となり、矛盾します。したがって、$2$は画像にはありません。体 $\mathbb{Q}$ は代数的に閉じていないため、$\mathrm{ACF}_0$ のモデルではなく、$\mathrm{ACF}_0$ から体へのステップは失敗します。
2. 1 つの変数の最大次数 $2$ の単項式は $1, x, x^2$ であるため、
$$
\forall c_1 \, \forall c_2 \, \forall c_3 \, \big( \forall x \, \forall y \, (c_1 + c_2 x + c_3 x x = c_1 + c_2 y + c_3 y y \to x = y) \to \forall z \, \exists x \, (c_1 + c_2 x + c_3 x x = z) \big) 。
$$
3. @lem:dfn-lefschetzの証明では、(2)から(3)の段階で@cor:lsk-compactness-consequenceを経由します。 (4)から(2)は(2)から(3)を経て再度使用します。
:::

## 演習

::: solution exr:dfn-small-definable
1. 要素 $0$ は $\forall y \, \neg (y < x)$ で定義され、各要素は $\delta_k$ または @ex:dfn-n-order で定義されます。セット $\{a_1, \dots, a_r\}$ は $\delta_{a_1}(x) \vee \dots \vee \delta_{a_r}(x)$ によって定義され、$\emptyset$ は $\neg (x = x)$ によって定義されます。
2. 回転 $i \mapsto i + 1$ モジュロ $4$ は、$C_4$ の自己同型です。 @thm:dfn-automorphism によって、定義可能なセット $X$ がそれ自体にマップされます。 $X$ に頂点が含まれる場合、その頂点には 4 つすべてが含まれます。
3. $0$ を修正する自己同型は、$1$ と $3$ を交換する恒等式と写像です。したがって、パラメーター $0$ を持つ定義可能なセットは、セット $\{0\}$、$\{2\}$、および $\{1, 3\}$ の和集合です。このような各結合は、$\{0\}$ による $x = c$、$\{1, 3\}$ による $E(x, c)$、$\{2\}$ による $\neg (x = c) \wedge \neg E(x, c)$、および論理和による結合など、定義可能です。したがって、$8$のようなセットがあります。
:::

::: solution exr:dfn-which-complete
1. @prop:dfn-th-complete により完了しました。
2. 不完全: 最小要素が $(\mathbb{N}, <)$ に存在し、$(\mathbb{Z}, <)$ に存在しません。
3. 完全: そのモデルは 1 つの要素を含むセットであり、そのうちの 2 つは同型であるため、要素的に等価であり、@prop:dfn-complete-iff-equivalent が適用されます。
4. 未完了です、作成者: @chk:dfn-categoricity。
5. @prop:dfn-acf-complete により完了しました。
6. 未完了: $\exists x \, (x \cdot x = 1 + 1)$ は $\mathbb{R}$ では true、$\mathbb{Q}$ では false です。
:::

::: solution exr:dfn-two-rounds
1. ラウンド $1$ Duplicator は任意の点に答えます。 $2$ ラウンドで、スポイラーが以前に選択したポイントをプレイした場合、デュプリケーターはそのパートナーに応答します。 spoiler がその下で再生される場合、Duplicator はパートナーの下の任意のポイントと同じ方法で上のポイントに応答します。どちらの次数にも端点がないため、答えが存在し、2 つのペアは部分同型写像を形成します。
2. スポイラーは $0$ を再生し、次に $\mathbb{Z}$ で $1$ を再生します。複製者は $q < q'$ という論理で答えなければなりません。そうしないと負けです。ラウンド $3$ スポイラーは $\mathbb{Q}$ で $(q + q') / 2$ をプレイします。デュプリケーターには、厳密に $0$ と $1$ の間の整数が必要ですが、整数はありません。
3. 密度センテンス $\forall x \, \forall y \, (x < y \to \exists z \, (x < z \wedge z < y))$ のランクは $3$ です。 $\mathbb{Q}$ では true、$\mathbb{Z}$ では false です。スポイラーの最初の 2 つの手は、$\mathbb{Z}$ で false となる $x$ および $y$ の値であり、彼の 3 つ目の手は、パートナーがいない $\mathbb{Q}$ の $z$ の値です。
:::

::: solution exr:dfn-real-order
$\{0\}$ は $x + x = x$ によって定義され、$\{1\}$ は $x \cdot x = x \wedge \neg (x + x = x)$ によって定義されます。実数は正方形の場合に限り $\geq 0$ であるため、$a \leq b$ は $\exists z \, (b = a + z \cdot z)$ が $(a, b)$ で成り立つ場合にのみ成り立ちます。 @thm:dfn-automorphism と $n = 2$ により、自己同型 $\pi$ は、$\pi(a) \leq \pi(b)$ の場合に限り、$a \leq b$ を満たします。
:::

::: solution exr:dfn-evens-z
マップ $x \mapsto x + 1$ は $(\mathbb{Z}, <)$ の自己同型です。偶数を奇数にマッピングするため、@thm:dfn-automorphism ではパラメーターなしで偶数のセットを定義できません。 $(\mathbb{Z}, +)$ では、式 $\exists y \, (y + y = x)$ がそれを定義します。自己同型 $x \mapsto x + c$ は、$\emptyset$ と $\mathbb{Z}$ が、パラメーターなしで $(\mathbb{Z}, <)$ で定義できる $\mathbb{Z}$ の唯一のサブセットであることを示しています。
:::

::: solution exr:dfn-infinite-sets
$T$ のモデルは無限集合です。同じサイズの 2 つのセットは全単射であり、空の言語では全単射は同型です。したがって、$T$ は無限のサイズごとにカテゴリカルです。モデルは $\mathbb{N}$ ですが、有限モデルはありません。言語は可算なので、$T$ は @thm:dfn-vaught までに完成します。 @prop:dfn-complete-iff-equivalent、$\operatorname{Th}(\mathbb{N}) = \operatorname{Cn}(T) = T$ による。
:::

::: solution exr:dfn-z-plus-z
$d(u, v)$ を $\mathbb{Z}$ の距離とし、$\mathbb{Z} + \mathbb{Z}$ では、$u$ と $v$ が同じコピー内にあり、そうでない場合は $\infty$ の距離を $d(u, v)$ とします。 Duplicator は、$i$ ラウンド後に @prop:dfn-linear-orders-rank の証明のプロパティを保持します。選択された点はパートナーと同じ順序であり、距離が一致するか、両方とも $2^{n - i}$ 以上です。番兵は必要ありません。スポイラーが最も近い選択ポイント $u < v$ の間で $x$ を再生すると、Duplicator はその証明のように応答します。 $x$ が選択されたすべてのポイントの下にある場合、$x$ が $e = 2^{n - i - 1}$ よりも近い場合は、最も小さいパートナーの下に同じ距離で答え、そうでない場合は、その下に $e$ の距離で答えます。どちらの注文にもエンドポイントがないため、これらのポイントが存在します。コピー間の $\mathbb{Z} + \mathbb{Z}$ の距離は $\infty$ であり、これは少なくとも各境界であるため、ケース分析が実行されます。 $n$ のラウンド後、選択された点は部分同型写像を形成します。各 $n$ の @thm:dfn-ef、$(\mathbb{Z}, <) \equiv_n \mathbb{Z} + \mathbb{Z}$ によって、各文には何らかのランク $n$ があります。つまり$(\mathbb{Z}, <) \equiv \mathbb{Z} + \mathbb{Z}$。
:::

::: solution exr:dfn-finite-structure
$A = \{a_1, \dots, a_m\}$ と $a_i$ を区別します。 $\Delta(x_1, \dots, x_m)$ を、$\mathfrak{A}$ と $a_1, \dots, a_m$ で成り立つ次の式の積とします。それらは、各関係記号 $R$ の $R(x_{i_1}, \dots, x_{i_r})$ またはその否定です。各機能シンボルの $f(x_{i_1}, \dots, x_{i_r}) = x_j$ $f$。および各定数 $c$ の $c = x_j$。 $\mathcal{L}$ と $m$ は有限であるため、そのような式は有限数存在します。させて
$$
\sigma = \exists x_1 \cdots \exists x_m \, \Big( \textstyle\bigwedge_{i < j} \neg (x_i = x_j) \wedge \forall y \, \textstyle\bigvee_{i} y = x_i \wedge \Delta \Big) 。
$$
$\mathfrak{A} \models \sigma$と$x_i = a_i$。 $\mathfrak{B} \models \sigma$ と証人 $b_1, \dots, b_m$ の場合、$a_i \mapsto b_i$ は全単射であり、$\Delta$ は関係、関数、定数を保持すると言います。つまり$\mathfrak{B} \cong \mathfrak{A}$。 $\operatorname{Th}(\mathfrak{A})$ の各モデルは $\sigma$ を満たすため、$\mathfrak{A}$ と同型です。 $\mathfrak{B} \equiv \mathfrak{A}$ が有限の場合、$\mathfrak{B} \models \sigma$ と $\mathfrak{B} \cong \mathfrak{A}$ になります。
:::

::: solution exr:dfn-z-not-categorical
@exr:dfn-z-plus-z により、$\mathbb{Z} + \mathbb{Z}$ は $\operatorname{Th}(\mathbb{Z}, <)$ のモデルであり、可算です。 $\mathbb{Z}$ では、任意の 2 つの要素の間には有限の数の要素のみが存在します。 $\mathbb{Z} + \mathbb{Z}$ では、$(0, 0)$ と $(1, 0)$ の間に無限に多くのものが存在します。同型はこの性質を維持するため、2 つの次数は同型ではありません。矛盾はありません。@thm:dfn-vaught は、カテゴリ性が完全性を与えるものであり、その逆ではないと述べています。
:::

::: solution exr:dfn-compute
プログラムは、対角線に $4$ を付けて、Duplicator が勝った最大ラウンド数の表を出力します。対角線上のエントリは、$\min(m, k) \leq 2$ の場合は $1$、$3 \leq \min(m, k) \leq 6$ の場合は $2$、$\min(m, k) \geq 7$ の場合は $3$ です。したがって、$m \neq k$ の場合、エントリは $\min(m, k) \geq 2^n - 1$ を含む最大の $n$、つまり $\lfloor \log_2 (\min(m, k) + 1) \rfloor$ になります。上限は @exr:dfn-linear-orders-sharp、下限は @prop:dfn-linear-orders-rank です。 $4$ 頂点と $C_4$ を持つパスでは、Duplicator が $2$ ラウンドで勝利します。どちらのグラフでも、各頂点には隣接する頂点と、隣接しない別の頂点があります。スポイラーは、隣接するパスが 1 つあるパスの終端までに $3$ ラウンドで勝利し、ランク $3$ の文 $\exists x \, \exists y \, (E(x, y) \wedge \forall z \, (E(x, z) \to z = y))$ がこれを示しています。 Examples/F2/efgame のテストでは両方の結果をチェックします。
:::

::: solution exr:dfn-embed-q
$A$ を $a_0, a_1, a_2, \dots$ としてリストします。 $k$ の再帰によって $h(a_k)$ を定義します。マップ $\{(a_i, h(a_i)) : i < k\}$ は順序を保ちます。 $\mathbb{Q}$ は密で端点がないため、$a_k$ が $a_0, \dots, a_{k - 1}$ に対して相対的に持つのと同じ位置に、$h(a_0), \dots, h(a_{k - 1})$ に対して相対的に同じ位置を持つ有理数 $q$ が存在します。これは @lem:dfn-extension の証明の後半であり、右側の次数のこれらのプロパティのみを使用します。 $h(a_k) = q$にしましょう。次に、$h$ は順序を保ち、順序が厳密であるため、$h$ は単射的になります。
:::

::: solution exr:dfn-dlo-completions
1. $M$ を可算モデルとし、$M'$ をエンドポイントのない $M$ とします。 $M$ の $a < b$ の場合、間に要素があり、エンドポイントではないため、$M' \neq \emptyset$ になります。 $M'$は密です。最小要素はありません。$m \in M'$ の下には、存在する場合は $M$ の最小要素があり、密度によりその間の $M'$ の要素が与えられます。 $M$ に最小要素がない場合、$m$ より下の要素は $M'$ にあります。同様に、$M'$ にも最大の要素はありません。 @thm:dfn-cantor、$M' \cong \mathbb{Q} \cap (0, 1)$による。 $M$ の最小要素を $0$ にマッピングし、最大要素を $1$ にマッピングすることで同型を拡張します (存在する場合)。
2. 最小の要素があることを $\lambda$ とし、最大の要素があることを $\gamma$ とします。 4 つの記号の選択肢に対して、$T_{\pm \pm}$ を $\operatorname{Cn}(T_0 \cup \{\pm \lambda, \pm \gamma\})$ とします。それぞれにはパート 1 によるモデルがあり、有限モデルはなく、パート 1 によって可算カテゴリカルです。@thm:dfn-vaught までに、それぞれが完了します。 $\lambda$ または $\gamma$ で異なるため、それらは異なります。 $T_0$ の完全拡張 $T'$ は $\lambda$ と $\gamma$ を決定するため、$T_{\pm \pm}$ が 1 つ含まれ、@chk:dfn-theories によってそれに等しくなります。つまり、正確には 4 つあります。
:::

::: solution exr:dfn-linear-orders-sharp
ヒントの主張を証明します。インターバル内のゲームはエンドが一致することを意味し、スポイラーによるインターバル外でのポイントは必要ありません。 Duplicator が一致する区間の外側の点を持つ区間内、または端で解答した場合、彼女はすぐに負けます。

$n = 0$ については、$g, g' \geq 1$ 以来、証明できるものは何もありません。 $n$ については主張が成立し、$g < g'$ は $g < 2^{n + 1}$ で成立するとします。 $g < 2^n$ の場合、スポイラーは $n$ のクレームにより $n$ ラウンドで勝ちます。それ以外の場合は $2^n \leq g < g'$、スポイラーはより長いインターバルのポイント $u' + 2^n$ を再生します。 $g' > 2^n$以降、内部にあります。デュプリケーターは $u + s$ に $1 \leq s \leq g - 1$ で応答します。

- $s < 2^n$ の場合、左側の部分の長さは $s \neq 2^n$ から $\min = s < 2^n$ になります。
- $s \geq 2^n$ の場合、右側の部分の長さは $g - s$ および $g' - 2^n$ になります。ここでは$g - s \leq g - 2^n < g' - 2^n$と$g - s \leq 2^{n + 1} - 1 - 2^n < 2^n$です。

どちらの場合も、スポイラーは、残りの $n$ ラウンドで、それらの部分でプレイされた $n$ のクレームによって勝ちます。

この演習では、$0$ と $m + 1$ を $L_m$ に追加し、$0$ と $k + 1$ を $L_k$ に追加します。長さ $m + 1 \neq k + 1$ は $m + 1 < 2^n$ を満たすため、スポイラーが $n$ ラウンドで勝ちます。
:::

::: solution exr:dfn-infinite-sets-qe
@lem:dfn-qe-one では、$\exists y \, \psi$ と $\psi$ をリテラルの結合として扱うだけで十分です。 $y$ のないリテラルは、$\exists y$ の範囲外に移動します。リテラルの $y = y$ は削除でき、$\neg (y = y)$ は $\psi$ を $\bot$ と同等にします。何らかの結合が $y = x_i$ である場合、$\exists y \, \psi$ は、$y$ に $x_i$ を代入した式 $\psi$ と同等です。それ以外の場合、$\psi$ は式 $\neg (y = x_i)$ の論理積であり、無限集合ではそのような $y$ が常に存在するため、$\exists y \, \psi$ は $\neg \bot$ と同等になります。したがって、$T$ には数量詞の削除があります。パラメータ $c_1, \dots, c_k$ を使用した $x$ の量化子のない式は、$x = c_i$、$c_i = c_j$、および真理値から構築されます。したがって、有限であるか有限の補数を持つセット $\{c_i\}$ のブール組み合わせを定義します。逆に、$\{c_1, \dots, c_k\}$ は $x = c_1 \vee \dots \vee x = c_k$ とその補数の否定によって定義されます。
:::

::: solution exr:dfn-ax-frobenius
1. $1 + 1 = 0$という文。
2. 特性 $p$ では、$0 < i < p$ を含む二項係数 $\binom{p}{i}$ は $0$ であるため、$(a - b)^p = a^p - b^p$ になります。 $a^p = b^p$ の場合は $(a - b)^p = 0$、フィールドには $0$ と等しいべき乗を持つ非ゼロ要素がないため、$a = b$ になります。このマップは、1 つの変数の次数 $p$ の多項式マップです。 @lem:dfn-ax-closure では全射なので、$K_p$ の各要素は $p$ 乗になります。
3. パート 2 と同様に単射が成り立ちます。多項式 $g$ および $h \neq 0$ を持つ $t = (g / h)^p$ を仮定します。続いて$t \cdot h^p = g^p$。左側の次数は $1 + p \deg h$ で、$p$ で割ると余り $1$ が残ります。右側の次数は $p \deg g$ で、余り $0$ が残ります。これは矛盾です。
:::

::: solution exr:dfn-vaught
ヴォートのテストでは、少なくとも言語のサイズ以上の無限のサイズでカテゴリカルである、有限モデルを持たない理論が求められます。可算言語の場合、これは @thm:dfn-vaught です。演習の理論 $T$ では、$<$ と $P$ を維持する有限部分同型写像 $p$ と、新しい点 $a$ を取得します。 $a$ がドメインの 2 点の間にあるとします。もう一方のモデルの一致区間には、$P$ の点と $P$ のない点が含まれます。 $P$ と $a$ の値が同じものを選択します。 $a$ をドメインのすべてのポイントの上に置きます。もう 1 つのモデルには端点がないため、最大のモデルの画像の上に点があり、それらの間に $P$ がある点とない点があります。以下の場合も同様です。したがって、@lem:dfn-extension の拡張ステップは $T$ にも当てはまり、@thm:dfn-cantor の証明により、$T$ が可算圏であることがわかります。 $T$ にはモデルがあります。$\mathbb{Q}$ と $P$ は、分母が $2$ の累乗である有理数のセットです。 $T$のモデルは無限にあるので、@thm:dfn-vaughtまでに$T$が完成します。
:::

::: solution exr:dfn-ehrenfeucht
1. $\mathfrak{A}$ と $\mathfrak{B}$ を $\mathrm{DLO}$ のモデルとする。 @lem:dfn-extension により、Duplicator は各有限部分同型をどちらかの側の任意の点で拡張できるため、$n$ ごとに $n$ ラウンドのゲームに勝ちます。 @thm:dfn-ef、$n$ごとに$\mathfrak{A} \equiv_n \mathfrak{B}$、つまり$\mathfrak{A} \equiv \mathfrak{B}$となります。
2. 1 つのセンチネルで @exr:dfn-z-plus-z の戦略を使用します。ゲーム前に、$\mathbb{N}$ の最小要素 $0$ が $\mathbb{N} + \mathbb{Z}$ の最小要素と一致します。 $\mathbb{N}$ の点と $\mathbb{Z}$ のコピーの点の間の距離は $\infty$ です。どちらの次数にも最大の要素がないため、選択されたすべての点より上の回答が存在し、最も選択された点よりも下では、@prop:dfn-linear-orders-rank のようにセンチネルがギャップの境界を定めます。したがって、Duplicator は $n$ ごとに $n$ ラウンドを獲得し、@thm:dfn-ef は $(\mathbb{N}, <) \equiv \mathbb{N} + \mathbb{Z}$ を獲得します。
:::

::: solution exr:dfn-langford
項は変数と定数 $b$ および $e$ です。 @lem:dfn-qe-one と @alg:dfn-dlo-qe の正規形により、式 $u < y$、$y < v$、$y = w$ の論理積から $\exists y$ を削除するだけで十分です。ここで、$u, v, w$ は $y$ 以外の変数または定数です。 $y < y$ を結合すると、$\bot$ になります。結合が $y = w$ の場合、$y$ の代わりに $w$ を置きます。それ以外の場合は、$U$ を下限 $u$ のセットとし、$V$ を上限 $v$ のセットとします。次に、$\exists y \, \psi$ は $T$ と同等です。
$$
\textstyle\bigwedge_{u \in U, \, v \in V} u < v \ \wedge \ \textstyle\bigwedge_{u \in U} u < e \ \wedge \ \textstyle\bigwedge_{v \in V} b < v 。
$$
$U$ と $V$ が両方とも空でない場合、密度は最大の $u$ と最小の $v$ の間の $y$ を与えます。 $V$ が空の場合、各 $u < e$ の場合は $y = e$ が機能し、一部の $u$ が $e$ に等しい場合は $y$ は存在しません。 $U$が空の場合も$b$と同様です。したがって、$T$ には数量詞の削除があります。

定数がなければ、唯一の変数が $x$ である原子式は $x = x$ または $x < x$ となるため、$x$ の量化子のない式は $\emptyset$ または宇宙全体を定義します。式 $\forall y \, (x = y \vee x < y)$ は、唯一の要素が最小要素であるセットを定義します。これは、少なくとも 2 つの要素を持つモデルにも含まれていません。
:::
