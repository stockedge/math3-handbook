---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:card-same-size
1. $n \mapsto n - 1$。その逆は $n \mapsto n + 1$ です。
2. $f(x) = 4x + 3$、その逆の $f^{-1}(y) = \frac{y - 3}{4}$。どちらも増加一次関数であり、$f(0) = 3$、$f(1) = 7$です。
3. $k(3) = \frac{3}{1 + 3} = \frac34$と$h(-\frac12) = \frac{-1/2}{1 - 1/2} = -1$。チェック：$k(-1) = \frac{-1}{1 + 1} = -\frac12$。
:::

::: answer chk:card-finite
1. ケース 2. 一部の $k \leq n + 1$ には $f(k) = n + 1$ があります。 $k \neq n + 2$ と $f$ は単射なので、$f(n + 2) \neq f(k) = n + 1$。
2. ハトは 13 人、穴は 12 か月です。 13 要素の集合から 12 要素の集合への関数は単射関数ではないため、1 か月を 2 人で分担します。
3. $\mathbb{N}$ からこのセットへの関数 $n \mapsto n^2$ は、$n^2 = m^2$ と $n, m \geq 0$ が $n = m$ を与えるため、単射的です。 @prop:card-nat-infinite により、セットは無限になります。
:::

::: answer chk:card-countable
1. $\pi(2, 5) = T(7) + 5 = 28 + 5 = 33$。 20 位の場合: $T(5) = 15 \leq 20 < 21 = T(6)$、つまり $d = 5$、$n = 20 - 15 = 5$、$m = 0$。ペアは$(0, 5)$です。
2. $\frac57 \leftarrow \frac52 \leftarrow \frac32 \leftarrow \frac12 \leftarrow \frac11$。 1 未満の分数は左の子であるため、その親は $\frac{a}{b - a}$ になります。 1 より大きい小数は、親 $\frac{a - b}{b}$ の右側の子になります。
3. 関数 $n \mapsto 2n + 1$ は、$\mathbb{N}$ から正の奇数への全単射です。もう 1 つの理由: セットは $\mathbb{N}$ (@cor:card-subset-countable) のサブセットです。
:::

::: answer chk:card-unions
1. 部屋$\pi(3, 2) = T(5) + 2 = 17$。
2. $c(a_1, a_2, a_3) = 2^{a_1 + 1} 3^{a_2 + 1} 5^{a_3 + 1}$、つまり $a_1 + 1 = 2$、$a_2 + 1 = 4$、$a_3 + 1 = 1$。リストは$(1, 3, 0)$です。
3. 可算セット (@prop:card-product-countable) を 2 つ組み合わせた $\mathbb{Q} \times \mathbb{Q}$ です。
:::

::: answer chk:card-diagonal
1. 対角線は $f(0)_0 = 1$、$f(1)_1 = 0$、$f(2)_2 = 1$ です。それぞれを反転します。$d$ が $(0, 1, 0)$ から始まります。
2. $(1, 0, 0, 1, 0, 0, 1)$。 0、3、6 の位は 3 の倍数です。
3. はい。ある位置から 0 であるシーケンスは、最後の 1 までの項である 0 と 1 の有限リストによって与えられます。自然数の有限リストは可算集合 (@prop:card-finite-sequences) を形成するため、これらのシーケンスも同様です。
:::

::: answer chk:card-cantor
1. $1 \notin f(1) = \varnothing$、つまり$1 \in D$。そして$2 \in f(2)$なので$2 \notin D$。したがって、$D = \{1\}$ は、$f(1)$ でも $f(2)$ でもありません。
2. 各 $n$ は $f(n) = \{0, \dots, n\}$ 内にあるため、$D = \varnothing$ になります。各値 $f(n)$ には 0 が含まれるため、$\varnothing$ には値がありません。
3. $\mathbb{N}$ から $\mathbb{Q}$ への包含 $n \mapsto n$ は単射です。
:::

::: answer chk:card-sb
1. 6 は偶数であるため $h(6) = 7$、7 は奇数であるため $h(7) = 6$ です。
2. $g(B)$ は偶数のセットなので、$C_0$ は奇数のセットです。次に$C_1 = g(f(C_0)) = \{4m \mid m \text{ odd}\}$と$C_2 = \{16m \mid m \text{ odd}\}$。
3. $\mathbb{Z}$ から $\mathbb{N}$ までの $\mathbb{N} \to \mathbb{Z}$、および $n \geq 0$ の $n \mapsto 2n$、$n < 0$ の $n \mapsto -2n - 1$ が含まれます。
:::

::: answer chk:card-ch
1. $\mathbb{N}$ のサイズ $\aleph_0$ と、連続体のサイズである $\mathbb{R}$ のサイズ ($\mathcal{P}(\mathbb{N})$ のサイズでもあります)。仮説によれば、厳密には両者の間にサイズはないということになります。
2. 可算集合の可算和集合 (@prop:card-countable-union) は可算選択を使用しました。カントールの定理とシュレーダー・バーンシュタインの定理を選択する必要はありません。
:::

::: answer chk:card-lean
1. 値は 5 です。`invFun m := m.1 / 2` 行で $10 / 2 = 5$ が計算されます。
2. これは $d_n$、斜めのエントリー $f(n)_n$ を反転したものなので、`false` と `true` の 0 と 1 を持つ $d_n = 1 - f(n)_n$ です。
3. 目標は `False` で、`f` が全射であるという仮説 `hf` が使用されます。
:::

## 演習

::: solution exr:card-explicit-bijections
1. $n \mapsto n + 5$、その逆の $m \mapsto m - 5$。
2. $n \mapsto 3n$、その逆の $m \mapsto m / 3$。
3. $n \mapsto 2n + 1$、その逆の $m \mapsto \frac{m - 1}{2}$。各奇数整数 $m$ は整数 $\frac{m - 1}{2}$ を与えます。
4. $x \mapsto 3x + 2$、その逆の $y \mapsto \frac{y - 2}{3}$。
5. $(a, b) \mapsto 2(a - 1) + b$。逆は、$k$ を $(\lceil k/2 \rceil, 2 - (k \bmod 2))$ に送信します。ここで、$\lceil x \rceil$ は、$x$ 以上の最小の整数です。表内: $1 \mapsto (1, 1)$、$2 \mapsto (1, 2)$、$3 \mapsto (2, 1)$、$4 \mapsto (2, 2)$、$5 \mapsto (3, 1)$、$6 \mapsto (3, 2)$。

いずれの場合も、2 つの関数を両方の順序で作成し、ID が得られることを確認します。
:::

::: solution exr:card-finite-or-not
1. $31^2 = 961$ および $32^2 = 1024$ 以降、32 個の要素 $0, 1, \dots, 31$ を持つ有限。
2. 可算無限。 $\mathbb{N}$ の部分集合であり、ユークリッドの定理 (@thm:infinitely-many-primes) により無限になります。
3. 可算無限。これは $\mathbb{Q}$ のサブセットであり、$n \mapsto \frac{1}{n + 1}$ は $\mathbb{N}$ からの注入です。
4. 数え切れないほど。 @exr:card-irrationals-uncountableを参照してください。
5. $2^{10} = 1024$ 要素を持つ有限。
6. 可算無限。単語は文字の有限リストであるため、@prop:card-finite-sequences が適用され、単語 a、aa、aaa などは、セットが無限であることを示します。
7. 数えられない、@cor:card-power-nat-uncountable 作。
:::

::: solution exr:card-pairing-compute
1. $\pi(5, 2) = T(7) + 2 = 30$と$\pi(0, 10) = T(10) + 10 = 65$。
2. $T(9) = 45 \leq 50 < 55 = T(10)$、つまり $d = 9$、$n = 5$、$m = 4$: ペア $(4, 5)$。そして $T(44) = 990 \leq 1000 < 1035 = T(45)$、つまり $d = 44$、$n = 10$、$m = 34$: ペア $(34, 10)$。
3. $T(d) \leq p$ は、$d^2 + d \leq 2p$、つまり $4d^2 + 4d + 1 \leq 8p + 1$、つまり $(2d + 1)^2 \leq 8p + 1$ を意味します。両側がプラスなので、これは $2d + 1 \leq \sqrt{8p + 1}$ または $d \leq (\sqrt{8p + 1} - 1)/2$ です。 $p$の対角線は、右側の床にあたる$T(d) \leq p$との最大の$d$になります。 $p = 1000$ の場合: $\sqrt{8001} \approx 89.45$、$(89.45 - 1)/2 \approx 44.2$、つまり $d = 44$。
4. Python の場合: `d = (math.isqrt(8*p + 1) - 1) // 2`、次に `n = p - d*(d + 1)//2` および `m = d - n`。整数の平方根は $\lfloor \sqrt{8p + 1} \rfloor$ を与え、$2d + 1$ は整数であるため、$2d + 1 \leq \lfloor \sqrt{8p+1} \rfloor$ のときに $2d + 1 \leq \sqrt{8p+1}$ が正確に当てはまります。したがって、この式はすべての $p$ に当てはまります。
:::

::: solution exr:card-pigeonhole-apply
1. ハトは 367 人、穴は最大でも 1 年 366 日です。
2. 穴は $\{1, 10\}$、$\{2, 9\}$、$\{3, 8\}$、$\{4, 7\}$、$\{5, 6\}$ の 5 つのペアで、各番号がそのペアに入ります。 5 つの穴に 6 つの数字があります。2 つは同じペアにあり、その合計は 11 です。
3. 穴は 4 で割ったときの 4 つの余り $0, 1, 2, 3$ です。5 つの整数のうち 2 つは同じ余りを持つため、それらの差は 4 の倍数になります。
4. 穴は 50 ペアの $\{1, 2\}, \{3, 4\}, \dots, \{99, 100\}$ です。 51 個の数字のうち 2 つは同じペアにあるため、連続しています。
:::

::: solution exr:card-diagonal-list
1. 対角線は $0, 1, 0, 0, 1$ なので、$d$ から $1, 0, 1, 1, 0$ が始まります。
2. $d$ は、場所 0 の $f(0)$ と、場所 1 の $f(1)$ とは、場所 0 の $f(2)$ とは、場所 3 の $f(3)$ と、場所 1 の $f(4)$ とは異なります。証明では、場所 $k$ での違いが保証されていますが、それ以前の違いも可能です。
3. いいえ、新しいリストもシーケンスのリストであるため、@thm:cantor-diagonal が適用され、それ自身の反転された対角線が欠落しています。シーケンスを 1 つずつ追加してもリストは完成しません。
:::

::: solution exr:card-lean-pigeonhole
```lean
example (f : Fin 10 → Fin 9) : ∃ x y, x ≠ y ∧ f x = f y :=
  Fintype.exists_ne_map_eq_of_card_lt f (by simp)
```

`by simp` は `Fintype.card (Fin 9) < Fintype.card (Fin 10)`、つまり $9 < 10$ を証明します。この声明には、「10 羽のハトが 9 つの穴に座っている場合、2 羽の異なるハト $x$ と $y$ が同じ穴に座っている」と書かれています。
:::

::: solution exr:card-finite-subsets
1. $b(\{0, 2, 3\}) = 1 + 4 + 8 = 13$。そして$100 = 64 + 32 + 4 = 2^6 + 2^5 + 2^2$なので$S = \{2, 5, 6\}$。
2. 各自然数は、異なる 2 の累乗の合計として、基数 2 で正確に 1 つの表記を持ちます。存在により $b$ は全射的となり、一意性により $b$ は単射的となります。逆変換では、$m$ を基数 2 の $m$ の数字 1 の位置のセットに送信します。
3. パート 2 では、集合 $F$ が可算になります。無限部分集合の集合 $I$ も可算であれば、$\mathcal{P}(\mathbb{N}) = F \cup I$ は @prop:card-union-two によって可算になります。これは @cor:card-power-nat-uncountable と矛盾します。
:::

::: solution exr:card-interval-bijection
1. $0 < x < 1$ の場合、値 $\frac{x}{1 - x}$ は正です。 $y > 0$ の場合、方程式 $y = \frac{x}{1 - x}$ から $x = \frac{y}{1 + y}$ が得られ、これは $(0, 1)$ に含まれます。したがって、$y \mapsto \frac{y}{1 + y}$ は逆関数であり、関数は @thm:bijective-iff-inverse による全単射です。
2. $0 < x < 1$、$\frac1x > 1$用。 $(1, \infty)$ から $(0, 1)$ への関数 $y \mapsto \frac1y$ は、$\frac{1}{1/x} = x$ 以来、その逆関数です。
3. $x \mapsto e^x$、その逆の $y \mapsto \ln y$。
4. パート 1 では $(0, 1) \approx (0, \infty)$、パート 3 では $\mathbb{R} \approx (0, \infty)$ が与えられます。対称性と推移性により、$(0, 1) \approx \mathbb{R}$。明示的な全単射は $x \mapsto \ln \frac{x}{1 - x}$ です。
:::

::: solution exr:card-union-finite
1. $f \colon A \to \{1, \dots, m\}$ と $g \colon B \to \{1, \dots, n\}$ を全単射とする。 $a \in A$ を $h(a) = f(a)$、$b \in B$ を $h(b) = m + g(b)$ とします。 $A$ と $B$ は互いに素であるため、これにより $A \cup B$ に 1 つの関数が定義されます。その逆は、$k \leq m$ を $f^{-1}(k)$ に、$k > m$ を $g^{-1}(k - m)$ に送信します。
2. $A$ および $B \setminus A$ は、共用体 $A \cup B$ と素です。また、$B$ は、$A \cap B$ と $B \setminus A$ の素結合です。パート 1、$\lvert A \cup B \rvert = \lvert A \rvert + \lvert B \setminus A \rvert$ および $\lvert B \rvert = \lvert A \cap B \rvert + \lvert B \setminus A \rvert$ による。引き算します。
3. $\lvert B \rvert = 0$ の場合は、$B = \varnothing$、$A \times B = \varnothing$ となります。 $n$ 要素を含むセットに式が成り立つと仮定し、$\lvert B \rvert = n + 1$ とします。 $b \in B$ を選択し、$B' = B \setminus \{b\}$ にします。この場合、$A \times B$ は、$\lvert A \rvert n$ 要素と $\lvert A \rvert$ 要素を持つ $A \times B'$ と $A \times \{b\}$ の素結合になります。パート 1、$\lvert A \times B \rvert = \lvert A \rvert (n + 1)$ による。
:::

::: solution exr:card-equinumerous-power
1. 逆関数下の画像である $S \subseteq A$ を $H(S) = h(S)$、$T \subseteq B$ を $K(T) = h^{-1}(T)$ とします。次に、$h(s)$ の各要素は $s$ に戻るため、$K(H(S)) = h^{-1}(h(S)) = S$ になります。同じく$H(K(T)) = T$。したがって、$H$ は全単射です。
2. 関数 $(b, b') \mapsto (h^{-1}(b), h^{-1}(b'))$ はその逆関数です。
3. 全単射 $h \colon \mathbb{Q} \to \mathbb{N}$ (@thm:rationals-countable) を実行します。パート 1 は $\mathcal{P}(\mathbb{Q}) \approx \mathcal{P}(\mathbb{N})$ を示します。パート 2 では、$\mathbb{Q} \times \mathbb{Q} \approx \mathbb{N} \times \mathbb{N}$ と @prop:card-pairing による $\mathbb{N} \times \mathbb{N} \approx \mathbb{N}$ が提供されます。
:::

::: solution exr:card-calkin-wilf-compute
1. $\frac15, \frac54, \frac47, \frac73, \frac38, \frac85, \frac57, \frac72, \frac27, \frac75, \frac58, \frac83, \frac37, \frac74, \frac45, \frac51$。
2. 左側の子 $\frac{a}{a + b}$ は 1 未満で、右側の子 $\frac{a + b}{b}$ は 1 より大きくなります。したがって、$a < b$ を持つ $\frac ab$ の場合、親 $\frac{a'}{b'}$ には $a' = a$ と $a' + b' = b$ があり、つまり $\frac{a}{b - a}$ になります。 $a > b$のケースは右の子と同じです。 $\frac37$ の親は、$\frac34$、$\frac31$、$\frac21$、および $\frac11$ です。
3. ルートから: $\frac21$ は右の子、$\frac31$ は右の子、$\frac34$ は左の子、$\frac37$ は左の子です。この単語は RRLL で、基数 2 の $1100$、つまり 12 です。パート 1 では、分数 $\frac37$ は 0 から数えて 12 の位にあります。
4. 最初の 4 つのレベルには $1 + 2 + 4 + 8 = 15$ の小数があるため、$\frac37$ は小数番号 $15 + 13 = 28$ になります。
:::

::: solution exr:card-irrationals-uncountable
1. $\mathbb{R} = \mathbb{Q} \cup (\mathbb{R} \setminus \mathbb{Q})$。両方の部分が可算である場合、$\mathbb{R}$ は @prop:card-union-two によって可算可能になり、@ex:card-reals-uncountable と矛盾します。
2. 関数 $x \mapsto a + (b - a) x$ は $(0, 1)$ から $(a, b)$ への全単射なので、$(a, b)$ は不可算です。その有理数は可算集合を形成するため、パート 1 の議論により、その無理数は不可算集合を形成します。
3. すべての実数が代数的である場合、$\mathbb{R}$ は可算になります。したがって、一部の実数は超越的であり、パート 1 の議論により、超越数は不可算集合を形成することさえあります。
:::

::: solution exr:card-no-universal-set
1. $V$ の各部分集合 $S$ は集合なので、$S \in V$ になります。
2. $\varnothing \in V$ なので、$V$ は空ではありません。 $x$ が $V$ のサブセットである場合は $r(x) = x$ とし、そうでない場合は $r(x) = \varnothing$ とします。次に、$S \in \mathcal{P}(V)$ ごとに $r \colon V \to \mathcal{P}(V)$、$r(S) = S$ となるため、$r$ は全射になります。これは、@prop:left-inverse-injective のように、包含の左逆反転です。
3. @thm:cantor-power-set は、$V \to \mathcal{P}(V)$ の関数は全射的ではないと言っています。したがって、$V$は存在しません。
4. $D = \{x \in V \mid x \notin r(x)\}$。各セットの $x$ は、$V$ のサブセットであり、パート 1 ではすべてのセット、$r(x) = x$、つまり $D = \{x \mid x \notin x\}$ です。こちらはラッセルセットです。カントールの証明をすべての集合の集合に適用すると、ラッセルのパラドックスが得られます。これがラッセルの発見方法です。
:::

::: solution exr:card-lean-cantor
```lean
example {α : Type} (f : α → α → Bool) : ¬ Function.Surjective f := by
  intro hf
  obtain ⟨a, ha⟩ := hf (fun x => !f x x)
  have h := congrFun ha a
  simp at h
```

ラインは `diagonal` のラインで、`ℕ` は `α` です。 $\alpha = \mathbb{N}$ の場合、関数 `ℕ → Bool` は 0 と 1 のシーケンスであるため、`f` はシーケンスのリストとなり、結果は @thm:cantor-diagonal になります。 $\alpha$ の場合、関数 $\alpha \to$ `Bool` は、@sec:diagonal-argument と同様に、$\alpha$ のサブセットのインジケーターです。したがって、`f` は $\alpha$ の各要素にサブセットを割り当てますが、その結果は、そのような割り当てがすべてのサブセットに到達しないことを示します。対角線を反転した `fun x => !f x x` は、カントールのセット $D$ のインジケーターです。
:::

::: hint exr:card-closed-open-interval
1. $n \geq 2$ を $h(0) = \frac12$、$h(1) = \frac13$、$h(\frac1n) = \frac{1}{n + 2}$、お互いを $x$ とします。ポイント $0, 1, \frac12, \frac13, \dots$ がゲストを演じ、それぞれが 2 部屋進みます。 $h$ が単射的であること、および $(0, 1)$ の各点が値であることを確認してください。
2. $n \geq 2$ の $0 \mapsto \frac12$ および $\frac1n \mapsto \frac{1}{n + 1}$ にも同じ考え方を使用します。
3. $c_0, c_1, \dots$ を、$c_0 = a$ で選択された可算無限のサブセットの要素とします。 ($a$ がサブセットにない場合は追加します。) $c_n$ を $c_{n+1}$ に送信し、他のすべての要素を修正します。これは $A$ から $A \setminus \{a\}$ への全単射です。
:::

::: hint exr:card-functions-uncountable
1. $g(n) = f_n(n) + 1$ にしましょう。次に、$g(n) \neq f_n(n)$、つまり $n$ ごとに $g \neq f_n$ になります。
2. 0 と 1 のシーケンスは、値 0 と 1 を持つ関数 $\mathbb{N} \to \mathbb{N}$ であるため、これを含めることは注入です。可算集合の部分集合は可算です。
3. 厳密に増加する関数 $f$ は、$\mathbb{N}$ の無限のサブセットである値のセット $f(\mathbb{N})$ によって決定されます。それぞれの無限サブセットは、1 つの厳密に増加する関数の値のセットです。つまり、その要素を昇順にリストします。 @exr:card-finite-subsets により、無限のサブセットは数えられないセットを形成します。
4. このような関数は、0 ではない最後の値までの値の有限リストによって与えられるため、@prop:card-finite-sequences が適用されます。
:::

::: hint exr:card-infinite-countable-subset
1. $A \setminus \{a_0, \dots, a_n\}$ が空の場合、$A = \{a_0, \dots, a_n\}$ は有限になります。新しいものは古いものを避けるため、要素は異なります。
2. $n \mapsto a_n$ は、$\mathbb{N}$ から $\{a_0, a_1, \dots\}$ への全単射です。パート 1 では、ルールなしで無限に多くの選択を行うため、従属選択と呼ばれる形式で選択の公理を使用します。必然的に、集合論の一部のモデルには、可算無限の部分集合を持たない無限集合が含まれます。
3. シーケンス内にない各 $x$ を $h(a_n) = a_{n+1}$、および $h(x) = x$ とします。次に、$h$ は $A$ から $A \setminus \{a_0\}$ への全単射です。
:::

::: hint exr:card-divisor-pigeonhole
1. 奇数部分 $m$ は、$n$ 要素を持つ $\{1, 3, 5, \dots, 2n - 1\}$ 内にあります。
2. 選択した 2 つの数字は同じ奇数部分を持ちます: $2^k m$ と $2^l m$ と $k < l$。 1 つ目は 2 つ目を割ります。
3. $\{n + 1, n + 2, \dots, 2n\}$。それらのうち 2 つの商は 1 より大きく 2 より小さいです。
4. $n$ ペア $\{1, 2\}, \{3, 4\}, \dots, \{2n - 1, 2n\}$ を穴として使用します。連続する 2 つの数字には 1 より大きい公約数はありません。
:::

::: hint exr:card-lean-odd
どちらの証明も `evenEquiv` に従います。 `left_inv` の場合、目標は `show` の次の `(2 * n + 1) / 2 = n` であり、`omega` がそれを証明しています。 `right_inv` の場合は、`obtain ⟨k, hk⟩ := m.2` および `ext` から始めて、次に `show 2 * (m.1 / 2) + 1 = m.1` および `omega` となります。値は `(oddEquiv 4).1 = 9` および `oddEquiv.symm ⟨11, by decide⟩ = 5` です。
:::

::: hint exr:card-algebraic-countable
1. $k$ の誘導。次数 1 の多項式には根が 1 つあります。次数 $k + 1$ の $p$ にルート $r$ がある場合、他のルートは $q$ のルートになります。
2. 各多項式 $p \neq 0$ について、その実根のセットは有限です。多項式は可算集合を形成するため、代数的数は有限集合の可算和集合になります。
3. それぞれ $\lvert c_i \rvert \leq N$ と $k \leq N$ であるため、高さ $N$ の多項式は最大 $N (2N + 1)^{N + 1}$ 個あります。高さ 1 の多項式の根、次に高さ 2 の多項式の根をリストし、繰り返しをスキップします。これでは選択の余地がありません。
4. $x$ および $-x$ の場合、最小の高さは 2 です。高さ 3 では、$\pm 2x$、$\pm x \pm 1$、$\pm x^2$ になります。ルートは $0$、$1$、$-1$ です。
:::

::: hint exr:card-plane-line
1. $x \mapsto (x, \frac12)$。
2. $g(x, y) = g(x', y')$の場合、奇数位と偶数位の桁を比較します。 $g(x, y)$ の小数は 9 だけで終わらない、このようなユニークな小数です。
3. $0.1919\dots = g(x, y)$ の場合、$y$ のすべての桁は 9 になります。
4. パーツ 1 と 2 では @thm:schroeder-bernstein を使用します。次に、パーツ 2 の @exr:card-equinumerous-power と同様に、$\mathbb{R} \times \mathbb{R} \approx (0, 1) \times (0, 1)$ を使用します。
:::
