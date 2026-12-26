---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:fol-terms
1. ポーランド語の形式は $\cdot S + x S S 0 + y 0$ です。各項の重みは $-1 + 0 - 1 + 1 + 0 + 0 + 1 - 1 + 1 + 1 = 1$ です。
2. $+ + x y z$ は $(x + y) + z$ という用語です。 $+ x + y$ には重み $0$ があり、項ではありません。内側の $+$ には 2 番目の引数がありません。 $S S S 0$ は $S(S(S(0)))$ という用語です。 $\cdot 0$ には重み $0$ があり、用語ではありません。
3. 重みは $k \cdot (1 - 2) + V = 1$ です。ここで、$V$ は変数の出現数です。つまり、$V = k + 1$。
:::

::: answer chk:fol-formulas
1. 正式な形式は$\forall x \, (R x c \to \exists y \, \neg R f y x)$です。その部分式は式自体、$(R x c \to \exists y \, \neg R f y x)$、$R x c$、$\exists y \, \neg R f y x$、$\neg R f y x$、および $R f y x$ です。
2. $\exists x \, (x < y)$ では、$x$ の出現は両方ともバインドされており、$y$ はフリーです。 $\forall y \, (y < x)$ では、$y$ の両方の出現がバインドされており、$x$ はフリーです。つまり$\operatorname{FV} = \{x, y\}$。
3. $\forall x \, (x = x)$、$\exists y \, \forall x \, (x = y)$、$0 < S(0)$ は文です。 $\forall x \, (x = y)$ には自由変数 $y$ があります。
:::

::: answer chk:fol-structures
1. $f^{\mathfrak{A}}(f^{\mathfrak{A}}(0)) = f^{\mathfrak{A}}(1) = 2$。 $(1, 2)$ と $(2, 2)$ のペアは $R^{\mathfrak{A}}$ 内にあるため、$b = 1$ と $b = 2$ になります。
2. 構造体は$\{0, 1, 2\}$上のリレーションなので、$2^9 = 512$があります。厳密な合計次数は、3 つの要素の次数ごとに 1 つずつ、合計 $3! = 6$ になります。
3. いいえ: 構造体のユニバースは空ではないため、$c$ には要素が必要です。 1 つの要素 $0$ の場合、選択肢は $c = 0$、$f(0) = 0$、および $R = \varnothing$ または $R = \{(0, 0)\}$ の 2 つの構造です。
:::

::: answer chk:fol-satisfaction
1. $\exists x \, R(x, x)$ は、$x = 2$ の場合は true です。 2 番目の文は true です。$1$ には $0$ からの矢印、$1$ からの $2$、および $0$ からの $3$ があります。
2. どちらも真実です。両方向にエッジを持つ 2 つの頂点はなく、$d$ には入力エッジがありません。
3. $\exists y \, (x < y)[s]$ は、$y = 2$ の場合は true です。句 7 は $s(y)$ を置き換えるため、値 $0$ は決して使用されません。 $(x < y)[s]$ は $1 < 0$ と言っていますが、これは誤りです。ここでは$s(y)$が使用されています。
:::

::: answer chk:fol-models
1. ユニバース $\{0, 1\}$ と $R$ の等価関係 $\{(0, 0), (1, 1)\}$ を考えます。各 $x$ には $y = x$ がありますが、$y$ には $R(0, y)$ と $R(1, y)$ はありません。
2. それは有効です。一部の $a$ が $R$ に失敗した場合、$x = a$ を取得します。その場合、$R(x)$ は false となり、その意味は true になります。 $R$ で失敗する要素がない場合、$\forall y \, R(y)$ は true となり、各 $x$ は機能します。宇宙は空ではないので、一つだけ存在します。
3. $\forall x \, \forall y \, \forall z \, ((x = y \vee x = z) \vee y = z)$。論理的には $\neg \lambda_3$ と同等です。
:::

::: answer chk:fol-substitution
1. 無料の $y$ は $R(x, y)$ のものであるため、結果は $\forall x \, R(x, f(x)) \wedge \exists y \, R(y, x)$ になります。 $f(x)$ という用語は置換できません。無料の $y$ は $\forall x$ の範囲内にあり、$x$ は $f(x)$ の変数です。結果は意図したものとは異なるものを示します。
2. いいえ。$R(z, x)$ の空き $x$ は $\exists z$ のスコープ内にあり、$z$ は $f(z)$ の変数です。
3. $\varphi = R(x)$ と $t = c$ を考えてみましょう。式 $\exists x \, R(x) \to R(c)$ は、$R = \{1\}$ および $c = 0$ を含む構造 $\{0, 1\}$ では失敗します。
:::

::: answer chk:fol-isomorphism
1. アイデンティティだけ。同型写像では、「$x$ が最小要素である」という式と各要素の値が保持されるため、$0$ が $0$ にマッピングされます。次に、$\{1, 2\}$ をそれ自体にマップし、順序を維持するため、$1$ と $2$ を修正します。
2. $\forall x \, \exists y \, (x < y)$ は、$(\mathbb{N}, <)$ では true、4 つの要素の順序では false になります。 $\exists x \, \forall y \, \neg (x < y)$、「最大の要素がある」はその逆です。
3. 2 番目の $x$ の名前を $y$: $\exists x \, R(x) \to \exists y \, S(y)$ に変更します。最初に $\exists x$ を引き出すと、$\forall x \, \exists y \, (R(x) \to S(y))$ が得られます。最初に $\exists y$ を引き出すと、$\exists y \, \forall x \, (R(x) \to S(y))$ が得られます。
:::

## 演習

::: solution exr:fol-terms-formulas
1. 用語: $S(x) + y \cdot 0$。
2. どちらでもない。その重みは $0 - 1 + 1 = 0$ であるため、項がなく、関係記号もありません。
3. 式：$S(0) < x + y$。
4. どちらでもない: $=$ には 2 つの項が必要で、それに続くのは $x$ だけです。
5. 式：$\exists x \, (x < y \to \forall y \, (x = y))$。
6. どちらでもない: $0$ は定数シンボルであり、量化子には変数が必要です。
7. 式：$\neg (x \cdot x = S(0))$。
:::

::: solution exr:fol-free-variables
1. $\{y\}$: $R(x, y)$ の $y$ は自由で、もう一方の $y$ は $\exists y$ によってバインドされています。
2. $\{x\}$: $R(x, c)$ の $x$ は、$\exists x$ の範囲外です。
3. $\varnothing$ ということで文章です。
4. $\{x, z\}$: $x$ は最初の部分が無料で、$z$ は 2 番目の部分が無料です。

パート 2 の式は例です。$x$ は $R(x, c)$ ではフリーであり、$\exists x \, R(x, x)$ ではバインドされています。
:::

::: solution exr:fol-evaluate-four
1. True: $f(c) = 1$、および $f(f(f(f(0)))) = f(f(f(1))) = f(f(2)) = f(3) = 1$。
2. True、$y = f(x)$ の場合: $(0, 1)$、$(1, 2)$、$(2, 3)$、および $(3, 1)$ のペアは $R^{\mathfrak{A}}$ 内にあります。
3. False: $(0, 1)$ と $(1, 2)$ は $R^{\mathfrak{A}}$ 内にありますが、$(0, 2)$ はありません。
4. False: $(b, 0)$ のペアは $R^{\mathfrak{A}}$ にありません。
5. $x = d$、$y = a$、$z = b$ で False: エッジ $(d, a)$ と $(a, b)$ は存在しますが、$(b, d)$ は存在しません。
6. False: エッジは $(a, b)$、$(b, c)$、$(c, a)$、$(d, a)$ であり、その逆はありません。
7. True: 各頂点には外向きのエッジがあります。
:::

::: solution exr:fol-evaluate-z5
1. $y = -x$ では両方とも真です。
2. $\mathbb{Z}_5$ で True: $1 \cdot 1 = 2 \cdot 3 = 4 \cdot 4 = 1$。 $2y$ は $6$ の偶数であるため、$x = 2$ での $\mathbb{Z}_6$ は false。
3. $5$ は素数であるため、$\mathbb{Z}_5$ では真です (F1、第 9 章)。 $\mathbb{Z}_6$ が false: $2 \cdot 3 = 0$。
4. $x = 2$: $2 \cdot 2 = 4$ と両方とも真です。
5. $\mathbb{Z}_5$ では真です。 $x = 1$ の $\mathbb{Z}_6$ では false。
6. どちらも誤りです。平方は $0, 1, 4$ モジュロ $5$ および $0, 1, 3, 4$ モジュロ $6$ であるため、$x = 2$ には平方根はありません。
:::

::: solution exr:fol-count-structures
1. $2 \cdot 2^2 \cdot 2^4 = 128$: $c$ には 2 つの選択肢、$f$ には 4 つの関数、$R$ には 16 の関係があります。
2. 定数と関数 $n^{n^2}$ には $n$ の選択肢があり、$A^2 \to A$、つまり $n \cdot n^{n^2}$ 構造になります。 $n = 2$ の場合、これは $2 \cdot 2^4 = 32$ です。
3. モデルは対称関係です。対称関係は、その 3 つのペア $(a, a)$ と、その 3 つのセット $\{a, b\}$ と $a \neq b$ によって固定されるため、$2^6 = 64$ が存在します。
:::

::: solution exr:fol-write-sentences
1. $\exists x \, \exists y \, \exists z \, (((\neg (x = y) \wedge \neg (x = z)) \wedge \neg (y = z)) \wedge \forall w \, ((w = x \vee w = y) \vee w = z))$。
2. $\forall x \, \neg (x < x)$、$\forall x \, \forall y \, \forall z \, ((x < y \wedge y < z) \to x < z)$、$\forall x \, \forall y \, ((x < y \vee x = y) \vee y < x)$、$\exists x \, \forall y \, (x = y \vee x < y)$、$\forall x \, \exists y \, (x < y)$の結合。
3. $\forall x \, \exists y \, (y \cdot y = x)$;そして$\forall x \, (\neg (x = 0) \to \exists y \, \exists z \, (((\neg (y = z) \wedge y \cdot y = x) \wedge z \cdot z = x) \wedge \forall w \, (w \cdot w = x \to (w = y \vee w = z))))$。 $2$ には平方根がないため、$\mathbb{Z}_5$ では両方とも false になります。
4. $\exists x \, \exists y \, (E(x, y) \wedge \forall z \, (E(x, z) \to z = y))$。
5. $\forall x \, \exists y \, (f(y) = x) \wedge \forall x \, \forall y \, (f(x) = f(y) \to x = y)$。
:::

::: solution exr:fol-coincidence-terms
1. $t$ が変数 $x$ の場合、$x \in \operatorname{var}(t)$、つまり $s_1(x) = s_2(x)$ になります。 $t$ が定数シンボルの場合、両方の値は $c^{\mathfrak{A}}$ になります。 $t = f(t_1, \dots, t_n)$ の場合、$s_1$ と $s_2$ は各 $\operatorname{var}(t_i) \subseteq \operatorname{var}(t)$ で一致するため、$t_i$ の値は帰納法仮説によって一致し、@prop:fol-term-value の条項 3 によって $t$ の値も一致します。
2. $(\mathbb{N}, <)$ では、$s_1(y) = s_2(y) = 3$、$s_1(x) = 0$、$s_2(x) = 5$ を持つ $\varphi = x < y$ を取得し、他の場所では 2 つの割り当てが等しくなります。
3. この定義では、各代入が満たされる場合に $\sigma$ が true であると述べています。 @thm:fol-coincidence によって、すべての割り当てが $\sigma$ を満たすか、どれも満たさないかのどちらかであるため、「false」は「$\sigma$ を満たす割り当てがない」ことを意味し、$\sigma$ が true でない場合は、$\mathfrak{A} \models \neg \sigma$ が正確に当てはまります。
:::

::: solution exr:fol-countermodel
1. ユニバース $\{0, 1\}$、$R = \{0\}$、$S = \{1\}$。
2. 同じ構造です。
3. ユニバース $\{0, 1\}$、$R = \{(0, 1), (1, 0)\}$。
4. $(\mathbb{N}, <)$: 各 $n$ には $n + 1$ があり、順序は推移的であり、$n < n$ はありません。

ここで、$\mathfrak{A}$ を有限とし、仮説を満たします。 $a_0 \in A$ を選択し、次に $k$ ごとに $a_{k + 1}$ と $(a_k, a_{k + 1}) \in R^{\mathfrak{A}}$ を選択します。推移性により、すべての $i < j$ に対して $(a_i, a_j) \in R^{\mathfrak{A}}$。 $A$ は有限であるため、一部の $i < j$ については $a_i = a_j$、次に $(a_i, a_i) \in R^{\mathfrak{A}}$ になります。
:::

::: solution exr:fol-z-q-addition
1. $\forall x \, \exists y \, (y + y = x)$。 $y = x/2$ の $\mathbb{Q}$ では true、$x = 1$ の $\mathbb{Z}$ では false です。 @thm:fol-isomorphism-invariance では、構造は同型ではありません。
2. $\forall x \, ((((x + x) + x) + x) + x = 0)$。
3. マップ $n \mapsto 2n$ は、$\mathbb{Z}$ から $2\mathbb{Z}$ への全単射で、$0$ を $0$、および $2(m + n) = 2m + 2n$ にマップします。したがって、これは同型写像であり、@thm:fol-isomorphism-invariance がその主張を与えます。
:::

::: solution exr:fol-valid-or-not
1. 有効: $R(x) \wedge S(x)$ の証人 $a$ は、$\exists x \, R(x)$ と $\exists x \, S(x)$ の両方の証人です。
2. 有効: $R$ の証人 $a$ は $R(a) \to S(a)$ を満たすため、$S(a)$ になります。
3. 無効です。ユニバース $\{0, 1\}$、$R = \{0\}$、$S = \varnothing$。この場合、$\forall x \, R(x)$ は false であるため、仮説が成立し、$R(0) \to S(0)$ は false になります。
4. 有効です。いくつかの $b$ が $\forall x \, (R(x, b) \leftrightarrow \neg R(x, x))$ を満たすとします。 $x = b$ を例に挙げると、次に $R(b, b) \leftrightarrow \neg R(b, b)$ になりますが、どの真理値も満たされません。これは @thm:russell の引数であり、「$x \in y$」の場合は $R(x, y)$ になります。
5. 有効: 各要素が $c^{\mathfrak{A}}$ に等しい場合、ユニバースは $\{c^{\mathfrak{A}}\}$ であり、任意の 2 つの要素は等しい。
6. 無効: 1 つの要素を持つ各構造では false です。
:::

::: solution exr:fol-count-models
プログラムは、$n = 1, 2, 3, 4$ に対して $1, 3, 19, 219$ の半順序と $1, 2, 5, 15$ の同値関係を与えます。第 6 章の F1 によれば、セット上の等価関係は、セットをそのクラスに分割することと同じです (@def:partition)。したがって、2 番目のリストは、$n$ 要素のセットのパーティションをカウントします。 $n = 3$ の場合、これらは 1 つのクラス、1 つの要素を分割する 3 つの方法、および 3 つのクラスです。 $1 + 3 + 1 = 5$。

$n = 4$ の場合、プログラムは $2^{16} = 65\,536$ 関係をテストします。各関係は、推移性公理の最大 $n^3 = 64$ ケースでテストされます。これにはほんの数秒かかります。 $n = 5$ の場合、$2^{25}$ の関係があり、その数は $512$ 倍であり、各テストのコストは約 2 倍になります。再帰性など、公理が早期に失敗する関係をスキップすると、検索が中断されます。
:::

::: solution exr:fol-simultaneous-substitution
1. 項については、$x_i[\bar t / \bar x] = t_i$、$x_i$ に含まれない変数と定数記号はそのまま、$f(u_1, \dots, u_k)[\bar t / \bar x] = f(u_1[\bar t / \bar x], \dots, u_k[\bar t / \bar x])$ となります。式の場合は、原子式の用語で置換し、接続詞を通過させ、$(Q y \, \psi)[\bar t / \bar x] = Q y \, \psi[\bar t' / \bar x']$ を設定します。ここで、$\bar t' / \bar x'$ は、$x_i = y$ のときに $t_i / x_i$ のペアが削除されたリストです。
2. $R(x, y)[y/x, x/y]$ は、$x$ を $y$ に、$y$ を $x$ に一度に置き換えて、$R(y, x)$ を与えます。一度に 1 つずつ、$R(x, y)[y/x] = R(y, y)$、次に $R(y, y)[x/y] = R(x, x)$。
3. 各 $i$ について、$\varphi$ の $x_i$ の自由な出現が $t_i$ の変数の量化子のスコープ内にない場合、$\varphi$ の $\bar x$ の代わりに $\bar t$ を呼び出します。その証が@thm:fol-substitutionの証です。用語については、$u$ の帰納法による $(u[\bar t / \bar x])^{\mathfrak{A}}[s] = u^{\mathfrak{A}}[s']$。量化子の場合 $Q y \, \psi$ では、$x_i = y$ または $x_i \notin \operatorname{FV}(Q y \, \psi)$ のペアを削除します。 by @thm:fol-coincidence これではどちらの側も変わりません。残った各ペアでは、$y \notin \operatorname{var}(t_i)$、つまり $t_i$ は、$s(y \mid a)$ と $s$ で同じ値を持ち、$y \neq x_i$、つまり $(s(y \mid a))' = s'(y \mid a)$ で同じ値になります。 $s(y \mid a)$ に基づく $\psi$ の帰納仮説により、各 $a$ の主張が得られます。
:::

::: solution exr:fol-homomorphism-positive
1. まず、@thm:fol-isomorphism-invarianceの証明と同様に$h(t^{\mathfrak{A}}[s]) = t^{\mathfrak{B}}[h \circ s]$。 $R(t_1, \dots, t_n)$ の場合は、条項 3 の一方向を使用します。 $t_1 = t_2$ の場合: $\mathfrak{A}$ の値が等しい場合、$h$ のイメージも同様です。 $\wedge$ および $\vee$ の場合は帰納法仮説を使用します。 $\exists x \, \psi$ の場合: $\mathfrak{A}$ の証人 $a$ は、$h \circ (s(x \mid a)) = (h \circ s)(x \mid h(a))$ 以降、$\mathfrak{B}$ の証人 $h(a)$ を与えます。 $\forall x \, \psi$ の場合: 各 $b \in B$ は一部の $a$ では $h(a)$ であり、$\psi$ は $s(x \mid a)$ の下の $\mathfrak{A}$ に保持されるため、$(h \circ s)(x \mid b)$ の下の $\mathfrak{B}$ に保持されます。
2. ID を $A = B = \{0, 1\}$、$R^{\mathfrak{A}} = \varnothing$、$R^{\mathfrak{B}} = \{(0, 0)\}$、および $h$ とします。次に、$\forall x \, \neg R(x, x)$ は $\mathfrak{A}$ では true、$\mathfrak{B}$ では false になります。
3. 全射は $\forall$ の場合にのみ使用されます。単射は使用されません。$=$ の場合は、等しい要素が等しいイメージを持つことだけが必要です。
:::

::: solution exr:fol-prenex-forms
1. 名前を$(\forall x \, R(x) \wedge \exists y \, S(y)) \to \exists z \, (R(z) \wedge S(z))$に変更します。仮説は $\forall x \, \exists y \, (R(x) \wedge S(y))$ と同等です。 @lem:fol-prenex-rules のパート 3 は量化子を切り替えて外に移動し、パート 4 は $\exists z$ を外に移動します: $\exists x \, \forall y \, \exists z \, ((R(x) \wedge S(y)) \to (R(z) \wedge S(z)))$。
2. $\neg \forall x \, \exists y \, (R(x) \to S(x, y))$、次に $\exists x \, \forall y \, \neg (R(x) \to S(x, y))$。
3. これを $(\exists x \, R(x) \to \exists y \, S(y)) \wedge (\exists y \, S(y) \to \exists x \, R(x))$ と書き込み、2 番目の部分の名前を $\exists u \, S(u) \to \exists w \, R(w)$ に変更します。部分は $\forall x \, \exists y \, (R(x) \to S(y))$ と $\forall u \, \exists w \, (S(u) \to R(w))$ になり、結合は $\forall x \, \exists y \, \forall u \, \exists w \, ((R(x) \to S(y)) \wedge (S(u) \to R(w)))$ で、量化子が 4 つあります。 $\leftrightarrow$ では各部分が 2 回使用されるため、元の 2 つの量化子は 4 つになりました。
4. ユニバース $\{0, 1\}$、$R = \{0\}$、$S = \{1\}$: $\forall x \, (R(x) \vee S(x))$ は true、$\forall x \, R(x) \vee \forall x \, S(x)$ は false。 @thm:fol-prenex の証明では、まず 2 つの部分のバインドされた変数の名前が別々に変更され、$\forall x \, \forall y \, (R(x) \vee S(y))$ と同等の $\forall x \, R(x) \vee \forall y \, S(y)$ が取得されます。
:::

::: solution exr:fol-relations-three
1. $\pi(E) = E$ と $(a, b) \in E$ の場合は、$(\pi(a), \pi(b)) \in E$ など、$(a, b)$ の軌道に沿って続きます。したがって、$E$ は軌道の和集合であり、それぞれの軌道の和集合は機能します。 $k$ 軌道では、$2^k$ のような関係が存在します。恒等式には、$9$ ペア上に $9$ 軌道があります: $512$ 関係。たとえば、$0$ と $1$ の転置には、軌道 $\{(0, 0), (1, 1)\}$、$\{(0, 1), (1, 0)\}$、$\{(0, 2), (1, 2)\}$、$\{(2, 0), (2, 1)\}$、および $\{(2, 2)\}$: $2^5 = 32$ があります。長さ $3$ のサイクルには、サイズ $3$: $2^3 = 8$ の 3 つの軌道があります。
2. $(512 + 3 \cdot 32 + 2 \cdot 8)/6 = 624/6 = 104$。
3. $\{0, 1\}$ では、恒等式は $16$ 関係を修正し、転置は $2^2 = 4$ を修正するため、$(16 + 4)/2 = 10$ クラスが存在します。ループごとに、クラスは次のとおりです。ループがない場合、$0$ と $1$ (3 クラス) の間にはエッジが存在しないか、一方のエッジまたは両方のエッジが存在します。 2 つのループでも同じことが当てはまります (3 クラス)。 1 つのループでは、エッジ、両方のエッジ、ループ要素からのエッジ、またはループ要素へのエッジが存在しません (4 クラス)。
:::

::: solution exr:fol-universal-substructure
1. $\mathfrak{B}$ で $\sigma = \forall x_1 \cdots \forall x_n \, \theta$ を true とし、$s$ を $\mathfrak{A}$ の代入とします。次に、$s$ は $\mathfrak{B}$ の割り当てであるため、$\mathfrak{B} \models \theta[s]$、@prop:fol-substructure-qf による $\mathfrak{A} \models \theta[s]$ になります。 $s$は任意だったので$\mathfrak{A} \models \sigma$。
2. $\mathfrak{A}$ の $\theta$ に対する証人 $a_1, \dots, a_n \in A$ は $B$ の要素であり、$\theta$ は @prop:fol-substructure-qf による $\mathfrak{B}$ で成り立ちます。
3. 厳密な全体秩序の 3 つの公理は普遍的です。順序が切り詰められた空でないサブセットは、@def:fol-substructure による部分構造であるため、パート 1 が適用されます。
4. $\delta$ が普遍文 $\sigma$ と同等であると仮定します。次に、$(\mathbb{Q}, <) \models \sigma$、つまりパート 1 までの $(\mathbb{Z}, <) \models \sigma$、つまり $(\mathbb{Z}, <) \models \delta$。これは誤りです。
:::

::: solution exr:fol-tarski-sequences
1. 逆マップはシーケンス $(a_0, a_1, \dots)$ を割り当て $v_i \mapsto a_i$ に送信します。
2. すべての $j \neq i$ の $b_j = a_j$ を含む各シーケンス $\bar b$ が $\varphi$ を満たす場合、シーケンス $\bar a$ は $\forall v_i \, \varphi$ を満たします。そして、そのような $\bar b$ が満たされるとき、それは $\exists v_i \, \varphi$ を満たします。パート 1 の全単射では、これらの $\bar b$ は代入 $s(v_i \mid b)$ であるため、節は節 6 と節 7 になります。
3. パート１の全単射に感動した@thm:fol-coincidenceです。
4. $\forall x \, \varphi$ の句は、各要素 $a$ について、$x$ が $a$ を意味するときに $\varphi$ が成立するかどうかを知る必要があります。 $\varphi$ に $x$ が空いている場合、それは文ではなく、それ自体の真理値はありません。したがって、再帰はすべての式に対して何かを定義する必要があり、満足することがそれです。したがって、真実は文の特殊な場合です。
:::

::: solution exr:fol-many-sorted
1. 数式の再帰の各ステップで変換を適用します。原子式はそのまま残ります。
2. $A^* = \bigcup_i A_i$ と $S_i^{\mathfrak{A}^*} = A_i$ とします。各関係および定数記号を $\mathfrak{A}$ のように解釈します。分類 $i_1, \dots, i_n$ の引数と分類 $j$ の値を持つ関数シンボル $f$ の場合、各 $k$ の $b_k \in A_{i_k}$ の場合は $f^{\mathfrak{A}^*}(\bar b) = f^{\mathfrak{A}}(\bar b)$ とし、それ以外の場合は $A_j$ の固定要素とします。翻訳された数式では、選択は重要ではありません。
3. $\varphi$ の帰納法により、並べ替え $i$ の変数を $A_i$ にマップする各代入 $s$ が $\mathfrak{A}^* \models \varphi^*[s]$ である場合に限り、$\mathfrak{A} \models \varphi[s]$ であることを証明します。項が同じ値を持つため、アトミックの場合が当てはまります。量化子の場合、$A_i$ の $x$ の各値に対して $\psi^*$ が成り立つとき、$\forall x \, (S_i(x) \to \psi^*)$ が $\mathfrak{A}^*$ で成り立ち、そのような各代入もまた正しい種類になります。
4. ソートごとに $i$: $\exists x \, S_i(x)$。 $i \neq j$: $\forall x \, \neg (S_i(x) \wedge S_j(x))$ の 2 種類の場合。有限の種類の場合: $\forall x \, (S_1(x) \vee \dots \vee S_m(x))$。並べ替え $i$ の各定数シンボル $c$: $S_i(c)$。パート 2 の各 $f$: $\forall x_1 \cdots \forall x_n \, ((S_{i_1}(x_1) \wedge \dots \wedge S_{i_n}(x_n)) \to S_j(f(x_1, \dots, x_n)))$。これらの文のモデルは、集合 $S_i$ に切り詰められ、多くのソート構造 $\mathfrak{A}$ であり、モデルはそのソートの範囲外の $f$ の値まで $\mathfrak{A}^*$ と一致します。
:::
