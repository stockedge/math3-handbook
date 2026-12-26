---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:zfc-russell
1. 3つとも。番号 $1$ はそれ自体のメンバーではありません。$\{1\} \notin \{1\}$ は $\{1\} \ne 1$ であり、$\{\{1\}\} \notin \{\{1\}\}$ は $\{\{1\}\} \ne \{1\}$ です。つまり、セットは$A$そのものです。これは $A$ の要素ではありません。これには 3 つの要素があり、$\{1\}$ と $\{\{1\}\}$ には 1 つの要素があります。
2. 床屋は $r$ の役割を果たし、「$y$ は $x$ を剃る」は $x \in y$ の役割を果たします。
3. マップは各 $x$ を $x$ に送信するため、対角セット $\{x \in U : x \notin f(x)\}$ は $\{x \in U : x \notin x\}$ になります。各セットは$U$になっておりますので、こちらは$\{x : x \notin x\} = R$となります。
:::

::: answer chk:zfc-language
1. $\neg \exists z \, (z \in x \wedge z \in y)$。
2. $\exists y \, \bigl( y \in x \wedge \forall z \, (z \in x \to z = y) \bigr)$。
3. $x \in x$ は 1 つの自由変数を持つ式であるため、これはクラスです。基本的に、$x \in x$ (@thm:zfc-no-self-member) を満たす集合は存在しないため、クラスには要素がなく、集合 $\emptyset$ になります。
:::

::: answer chk:zfc-separation
1. 各 $z$: $z = a$ または $z = a$ の場合に限り、$z \in \{a, a\}$、$z = a$ の場合に限り、$z \in \{a\}$ の場合に限り。拡張性により、2 つのセットは等しいです。
2. $A \setminus (A \setminus B) = \{x \in A : x \notin A \setminus B\}$。 $x \in A$ の場合、条件 $x \notin A \setminus B$ は $x \notin A$ または $x \in B$ を示します。これは、ここでは $x \in B$ を意味します。したがって、セットは$\{x \in A : x \in B\} = A \cap B$です。
3. $\bigcap \mathcal{F} = \{3\}$。
:::

::: answer chk:zfc-pairing-union
1. $\bigcup \{\{\emptyset\}, \{\emptyset, \{\emptyset\}\}\} = \{\emptyset, \{\emptyset\}\}$、および$\bigcup \bigcup \{\{\{\emptyset\}\}\} = \bigcup \{\{\emptyset\}\} = \{\emptyset\}$。
2. $x \in \bigcup \mathcal{P}(A)$ の場合、一部の $B \subseteq A$ については $x \in B$、つまり $x \in A$ になります。 $x \in A$ の場合は、$x \in A$ と $A \in \mathcal{P}(A)$、つまり $x \in \bigcup \mathcal{P}(A)$ になります。
3. ペアリングすると $\{a, b\}$ と $\{c\} = \{c, c\}$ が得られ、再度ペアリングすると $\{\{a, b\}, \{c\}\}$ が得られ、ユニオンすると $\{a, b\} \cup \{c\} = \{a, b, c\}$ が得られます。拡張性により、結果がユニークになります。
:::

::: answer chk:zfc-infinity-replacement
1. $S(S(S(\emptyset))) = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$。それには3つの要素があります。
2. いいえ。$\{\emptyset\}$ は含まれていますが、セット自体である $S(\{\emptyset\}) = \{\emptyset, \{\emptyset\}\}$ は含まれていません。
3. $F[\{\emptyset, \{\emptyset\}\}] = \{\{\emptyset\}, \{\{\emptyset\}\}\}$。ペアリングすると $\{\emptyset\}$ と $\{\{\emptyset\}\}$ が得られ、再度ペアリングすると画像が得られます。リストできる有限集合のイメージはペアリングとユニオンから得られるため、ここでは置き換える必要はありません。
:::

::: answer chk:zfc-foundation-choice
1. $\emptyset$のみ。他の 3 つの要素にはそれぞれ $\emptyset$ または $\{\emptyset\}$ が含まれており、両方ともセットの要素です。
2. $\{a, \{a\}\} = a$ の場合は、$a \in \{a, \{a\}\} = a$ ですが、@thm:zfc-no-self-member はこれを禁止します。
3. $X$の自然数の順序で最小の要素を$f(X)$とする。 $\omega$ の空ではない各部分集合には最小要素 (第 2 章) があるため、$f$ は式で定義され、$\mathcal{P}(\omega) \times \omega$ で分離すると集合として得られます。
:::

::: answer chk:zfc-hereditarily-finite
1. $6 = 2^1 + 2^2$、つまり$d(6) = \{d(1), d(2)\} = \{\{\emptyset\}, \{\{\emptyset\}\}\}$。 $9 = 2^0 + 2^3$、つまり$d(9) = \{\emptyset, \{\emptyset, \{\emptyset\}\}\}$。 $\{\{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$のコードは$2^1 + 2^3 = 10$です。
2. $11 = 2^0 + 2^1 + 2^3$、つまり要素のコードは $0$、$1$、$3$ になります。それらの結合は $\emptyset \cup \{\emptyset\} \cup \{\emptyset, \{\emptyset\}\} = \{\emptyset, \{\emptyset\}\}$ で、コードは $3$ です。
3. 遺伝的に有限な各集合は有限であり、$\omega$ は無限です (@exr:zfc-successors-differ)。
:::

::: answer chk:zfc-lean
1. `ZFSet.mem_sep`。その引数 `p` は、タイプ `ZFSet → Prop` のすべてのプロパティを範囲とし、Leanはそれらを定量化できるため、1 つの定理で各式をカバーします。
2. 後継 $S(n) = n \cup \{n\}$: セット `n` に要素 `n` を追加したもの。
3. これは、`hU : r ∈ U` とケース仮説 `h : r ∉ r` を使用します。これらは合わせて、`r` が `U` 内にあり、$x \notin x$ を満たすことを示します。
:::

## 演習

::: solution exr:zfc-union-power
1. $\bigcup A = \{\emptyset, \{\emptyset\}\}$、$\bigcup B = \{\emptyset, \{\emptyset\}\}$、$\bigcup \bigcup B = \{\emptyset\}$。ユニオン、1 回または 2 回適用されます。
2. $A \cap B = \{\{\emptyset\}\}$ と $A \setminus B = \{\emptyset, \{\emptyset, \{\emptyset\}\}\}$ を分離します。 $A \cup B = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}, \{\{\emptyset\}\}\}$、ペアリングとユニオンによる。
3. $\mathcal{P}(B) = \{\emptyset, \{\{\emptyset\}\}, \{\{\{\emptyset\}\}\}, B\}$ および $\mathcal{P}(\bigcup B) = \{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}, \{\emptyset, \{\emptyset\}\}\}$、冪集合別。
:::

::: solution exr:zfc-which-sets
1. セット：インフィニティと冪集合による$\mathcal{P}(\omega)$です。
2. 適切なクラス: $\mathbf{V}$ (@thm:zfc-no-universal-set) です。
3. $\omega$からの分離によるセットです。基礎下の $\omega$ に相当します。
4. ちゃんとしたクラス。セット $B$ の場合、各セット $y$ のセット $\{\emptyset, y\}$ は $B$ に含まれるため、$y \in \bigcup B$ および $\bigcup B$ にはすべてのセットが含まれます。
5. セット: ペアリングとユニオンによる $\bigcup \{a, b\} = a \cup b$ です。
:::

::: solution exr:zfc-formulas
1. $\forall z \, (z \in x \to z \in y)$。
2. $\forall w \, (w \in z \leftrightarrow w = x \vee w = y)$。
3. $\forall w \, \bigl( w \in z \leftrightarrow \exists u \, (u \in x \wedge w \in u) \bigr)$。
4. $\forall w \, \bigl( w \in z \leftrightarrow \forall u \, (u \in w \to u \in x) \bigr)$。
:::

::: solution exr:zfc-codes-small
1. $2^1 + 2^2 = 6$、$2^0 + 2^1 + 2^2 = 7$、$2^3 = 8$。
2. $20 = 2^2 + 2^4$ と $d(4) = \{d(2)\}$ なので、$d(20) = \{\{\{\emptyset\}\}, \{\{\{\emptyset\}\}\}\}$。 $100 = 2^2 + 2^5 + 2^6$、つまり$d(100) = \{\{\{\emptyset\}\}, \{\emptyset, \{\{\emptyset\}\}\}, \{\{\emptyset\}, \{\{\emptyset\}\}\}\}$。
3. ちょうど 2 つの 1 ビットを持つコード: $3, 5, 6, 9, 10, 12$。
:::

::: solution exr:zfc-no-universal
1. $r_A \in A$ の場合、$r_A$ の定義により、$r_A \notin r_A$ のときは正確に $r_A \in r_A$ になります。これは矛盾しているので、$r_A \notin A$。
2. $r_A \subseteq A$、つまり $r_A \in \mathcal{P}(A)$、パート 1 による $r_A \notin A$。
3. $U$ に各セットが含まれている場合は、パート 2 で禁止されている $\mathcal{P}(U) \subseteq U$ になります。
:::

::: solution exr:zfc-separation-replacement
1. $a = \{\emptyset\}$ と $\psi(x, y) = (x \ne \emptyset \wedge y = x) \vee (x = \emptyset \wedge y = \{\emptyset\})$ を考えてみましょう。次に、$F(\emptyset) = \{\emptyset\}$、$F(\{\emptyset\}) = \{\emptyset\}$、$F(\{\{\emptyset\}\}) = \{\{\emptyset\}\}$、つまり $F[A] = \{\{\emptyset\}, \{\{\emptyset\}\}\}$、つまり $\{x \in A : x \ne \emptyset\}$ になります。
2. $\varphi$ が失敗した $x$ の値が画像に表示されます。 $\emptyset$ および $\emptyset$ が失敗した $\varphi$、または $\emptyset \notin A$ の場合、画像には分離されたセットにない要素が含まれます。
3. $a \in A \setminus B$ を修正し、$\psi(x, y) = (x \notin B \wedge y = x) \vee (x \in B \wedge y = a)$ にします。 $A$ 上の画像は $A \setminus B$ です。
:::

::: solution exr:zfc-pairing-replacement
1. $\emptyset$ の唯一のサブセットは $\emptyset$ です。 $\{\emptyset\}$ のサブセットは $\emptyset$ と $\{\emptyset\}$ です。拡張性は、リストされたセットがまさにこれらの要素を持っていることを示しています。
2. $\psi(x, y) = (y = a)$ にしましょう。 $\{\emptyset\}$ では、値 $a$ が 1 つあるため、画像 $\{a\}$ はセットになります。
3. 画像は $\{a\}$ です。$\{\emptyset, \{\emptyset\}\}$ の両方の要素は $a$ に移動します。
4. 証明には最初に 1 セットが必要です。任意の集合 $A$ から分離すると $\emptyset = \{x \in A : x \ne x\}$ が得られ、無限の公理によりそのような集合 $A$ が得られます。
:::

::: solution exr:zfc-no-loops
1. セット $\{a, b, c\}$ は空ではありません。その要素 $a$ は $c$ で満たされ、$b$ は $a$ で満たされ、$c$ は $b$ で満たされます。したがって、財団が禁止している$\in$最小限の要素はありません。
2. 同じ引数が $\{a_1, \dots, a_n\}$ にも適用されます。各 $a_i$ には $a_{i-1}$ が含まれ、$a_1$ には $a_n$ が含まれます。
3. $x = \{x\}$の場合は$x \in x$。 $x = \{\{x\}\}$ の場合は $x \in \{x\} \in x$、長さ 2 のループ。
:::

::: solution exr:zfc-intersection
1. $y = A$ および $y = B$ の場合は $x \in y$、$x \in A \cap B$ の場合に限り、$x \in \bigcap \{A, B\}$。
2. $x \in \bigcap \mathcal{F}$ の場合、各 $y \in \mathcal{F}$、特に $y = X$ の $x \in y$。 $\mathcal{F}$ が空でない場合は、$X \in \mathcal{F}$ を選択します。次に$\bigcap \mathcal{F} \subseteq X \subseteq \bigcup \mathcal{F}$。
3. $\mathcal{F} = \emptyset$ の場合、条件 $y \in \mathcal{F}$ は決して成立しないため、各 $x$ は式を満たします。クラスは $\mathbf{V}$ であり、セットではありません。
:::

::: solution exr:zfc-hf-power-code
1. @thm:zfc-ackermann により、$c(y)$ の 1 ビットは $y$ の要素のコードとなり、$n$ の 1 ビットは $x$ の要素のコードになります。したがって、$c(y)$ の各 1 ビットが $n$ の 1 ビットである場合は、$y \subseteq x$ になります。
2. $\mathcal{P}(x)$ の要素は $x$ のサブセット $y$ であり、$c(y)$ は $n$ のサブマスク上で実行されます。 $c$ の式で合計が得られます。
3. $3$ のサブマスクは $0, 1, 2, 3$ なので、$c(\mathcal{P}(d(3))) = 1 + 2 + 4 + 8 = 15$、つまり $H_3 = \mathcal{P}(H_2)$ のコードになります。 $5$ のサブマスクは $0, 1, 4, 5$ なので、$c(\mathcal{P}(d(5))) = 1 + 2 + 16 + 32 = 51$ になります。
:::

::: solution exr:zfc-rank-codes
1. $d(n)$ は、各要素 $d(i)$ ($i$ の場合は $n$ の 1 ビット) が $d(n)$ のサブセットである場合、推移的です。 @exr:zfc-hf-power-code とは、$i$ が $n$ のサブマスクであることを意味します。
2. パート 1 のテスト、`n` の各 1 ビット `i` に対する `i &^ n == 0` では、コードは $0, 1, 3, 7, 11, 15, 23, 31, 39, 47, 55, 63$ になります。
3. $H_4$ には 6 つの推移セットがあり、コードは $0, 1, 3, 7, 11, 15$ です。 $H_5$ には 4131 個の推移セットがあります。
:::

::: solution exr:zfc-singletons-proper
1. 各セット $y$ では、セット $\{y\}$ は $\mathbf{S}$ にあるため、$y \in \bigcup \mathbf{S}$ になります。
2. 各セットを含むセットは存在しないため (@thm:zfc-no-universal-set)、$\mathbf{S}$ はセットではありません。
3. $y \ne \emptyset$ の場合、セット $\{\emptyset, y\}$ には 2 つの要素があり、$y$ および $\emptyset \in \{\emptyset, \{\emptyset\}\}$ が含まれます。したがって、クラスの結合には各セットが含まれることになります。
:::

::: solution exr:zfc-successors-differ
1. $n = 0$ の場合、セット $s_0 = \emptyset$ には要素がありません。 $k \le n$ ごとにクレームを想定します。続いて$s_{n+1} = \{s_0, \dots, s_{n-1}\} \cup \{s_n\} = \{s_0, \dots, s_n\}$。各 $k < n$ に $s_n \ne s_k$ がある場合、$n + 1$ 要素があり、$s_k$ には $k$ 要素があり、$s_n$ には $n$ があるため、これが当てはまります。
2. $m \ne n$ の場合、$s_m$ と $s_n$ の要素数は異なります。
3. 帰納集合には各 $s_n$ が含まれており、これらはすべて異なるため、$\mathbb{N}$ の全単射のサブセットがあります。
:::

::: solution exr:zfc-hf-finite
1. $x \in H_n$ にしましょう。チェーン $x = y_0 \ni y_1 \ni \dots$ に沿って、集合 $y_k$ は @lem:zfc-stages ごとの $H_{n-k}$ 内にあるため、各 $y_k$ はいくつかの $H_m$ 内にあり、有限です。
2. $x$ が第 2 の意味で遺伝的に有限であるとし、$Y = \{y \in T(x) : y \notin \mathrm{HF}\}$ が空ではないと仮定します。基礎により、$y \cap Y = \emptyset$ を持つ要素 $y$ を持ちます。 $y$ の各要素は $Y$ ではなく $T(x)$ にあるため、$\mathrm{HF}$ にあります。集合 $y$ は、$x$ からのチェーン上にあるため、有限です。したがって、$y$ は、$\mathrm{HF}$ の有限部分集合であり、@thm:zfc-hf-model の証明のように $y \in \mathrm{HF}$ です。これは $y \in Y$ と矛盾します。したがって、$Y$ は空で、$x \in T(x)$ は $\mathrm{HF}$ 内にあります。
3. Foundation は要素 $y$ を与えます。これがないと、$x = \{x\}$ を含むセット $x$ は $T(x) = \{x\}$ を持ち、$x$ からのすべてのチェーンは有限集合を通過しますが、$x$ は $H_n$ に含まれません。
:::

::: solution exr:zfc-hf-arith
1. $c(x \cup y)$ の 1 ビットは、$x$ または $y$ の要素のコード、$m$ または $n$ の 1 ビットです。 「and」についても同じ推論で交差点が得られます。
2. $\{x, y\}$ には、コード $m$ および $n$ の要素があるため、そのコードにはこれら 2 つの 1 ビットがあり、$m = n$ の場合は 1 つになります。結合 $\bigcup x$ は $x$ の要素の結合であるため、パート 1 が各要素に適用されます。
3. $S(x) = x \cup \{x\}$、つまり$c(S(x)) = m \mathbin{|} 2^m$。 $m < 2^m$ 以降、$m$ のビット $m$ は 0 なので、or は合計になります。これが$x \notin x$という事実です。
4. $c(S(d(3))) = 3 + 8 = 11$、および$c(\bigcup d(11)) = 0 \mathbin{|} 1 \mathbin{|} 3 = 3$。
:::

::: solution exr:zfc-hf-foundation
1. $H_0$ が空であるため、$n \ge 1$。セット $y$ は $H_n = \mathcal{P}(H_{n-1})$ にあるため、$y \subseteq H_{n-1}$ になります。 $z \in y \cap x$ の場合は $z \in x \cap H_{n-1}$ となり、$n$ の選択と矛盾します。
2. 証明では、@lem:zfc-stages のステージと $\mathbb{N}$ の最小数原理のみを使用します。 $\mathrm{HF}$ 以外のセットには基盤を使用しません。
3. $x_0 \in H_n$ の場合、$x_k \in H_{n-k}$ × @lem:zfc-stages、つまり $x_n \in H_0 = \emptyset$ ですが、これは false です。したがって、そのような各シーケンスは最大 $n$ ステップ後に停止します。
:::

::: solution exr:zfc-fraenkel
1. 誘導によって。各自然数は小さいものの集合であるため、$W_0 = \omega$ は推移的です (第 2 章)。 $W_n$ が推移的で $y \in W_{n+1}$ の場合、$y \in W_n$ または $y \in \mathcal{P}(W_n)$。どちらの場合も $y \subseteq W_n \subseteq W_{n+1}$ です。
2. $\omega \subseteq W_0$、つまり$\omega \in W_1$。 $a \in W_m$、$b \in W_n$、$x \in W_n$ を $n \ge m$ とします。次に、$\{a, b\} \subseteq W_n$、つまり $\{a, b\} \in W_{n+1}$ です。 $\bigcup x$ の各要素は、パート 1 を 2 回使用することで $W_n$ に含まれるため、$\bigcup x \in W_{n+1}$ になります。 $x$ の各サブセットは $W_n$ のサブセットであるため、$W_{n+1}$ 内にあります。続いて$\mathcal{P}(x) \subseteq W_{n+1}$、$\mathcal{P}(x) \in W_{n+2}$。
3. $\omega \notin \omega$。 $\mathcal{P}^n(\omega) \notin W_n$ と $\mathcal{P}^{n+1}(\omega) \in W_{n+1}$ があるとします。どちらの定義でも、パート 1 では $\mathcal{P}^{n+1}(\omega) \subseteq W_n$ になります。その後、$\mathcal{P}^n(\omega) \in W_n$ となり、矛盾します。
4. セットが $W_n$ にある場合、パート 1 による $W_n$ のサブセットとなり、$\mathcal{P}^n(\omega) \in W_n$ はパート 3 と矛盾します。各 $\mathcal{P}^n(\omega)$ は $\mathbf{M}$ にあるため、$n \mapsto \mathcal{P}^n(\omega)$ の下にある $\omega$ のイメージが $\mathbf{M}$ から欠落します。
:::

::: solution exr:zfc-mirimanoff
1. $x$ の要素 $y$ からのチェーンは $x \ni y \ni \dots$ まで伸びているため、有限です。要素が通常である集合からのチェーン $x \ni x_1 \ni \dots$ は、有限である $x_1$ からのチェーンとして継続します。
2. $\Omega$ の要素は普通なので、パート 1 では $\Omega$ が普通で、$\Omega \in \Omega$ になります。すると、$\Omega \ni \Omega \ni \Omega \ni \dots$は無限連鎖なので、$\Omega$は普通ではありません。これは矛盾です。
3. 無限連鎖 $x_0 \ni x_1 \ni \dots$ は、$\omega$ での置換によって集合 $\{x_0, x_1, \dots\}$ を与えますが、それには $\in$ 最小要素がありません。したがって、基本的には各セットは普通であり、パート 2 では再び @thm:zfc-no-universal-set を証明します。
:::
