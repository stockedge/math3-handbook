---
title: 演習
---

::: exercise exr:nq-peano-or-not {level=1}
スタート $z$ とステップ $s$ の各セットがペアノ システム (@def:peano-system) であるかどうかを決定します。そうでない場合は、失敗するそれぞれの公理に名前を付け、その理由を述べてください。

1. 2 のべき乗、$\{1, 2, 4, 8, \dots\}$、$z = 1$ と $s(x) = 2x$。
2. $\mathbb{Z}$ と $z = 0$ および $s(n) = n + 1$。
3. $\mathbb{N}$ と $z = 0$ および $s(n) = n + 2$。
4. $\{0\}$と$z = 0$、$s(0) = 0$のセットです。
5. $\mathbb{N}$ と $z = 1$ および $s(n) = n + 1$。
:::

::: exercise exr:nq-compute-recursion {level=1}
1. @sec:nat-arithmetic と同様に、@eq:nq-add と @eq:nq-mul から $2 + 3$ と $3 \cdot 2$ を段階的に計算します。必要に応じて、$3 = s(2)$ のように各番号を後続番号として書き込みます。
2. $X = \mathbb{N}$、$a = 3$、$g(x) = x^2$ による再帰定理 (@thm:recursion-theorem) は、関数 $f$ を与えます。 $f(0)$、$f(1)$、$f(2)$、$f(3)$ を計算し、$f(n)$ の式を見つけます。
3. 定理は $X = \{0, 1\}$、$a = 0$、$g(x) = 1 - x$ に対してどの関数 $f$ を与えますか? $n$と$f(n) = 1$のセットについて説明します。
:::

::: exercise exr:nq-add-assoc {level=1}
すべての $k, m, n \in \mathbb{N}$ について $(k + m) + n = k + (m + n)$ であることを証明します。 $n$ では誘導を使用し、@eq:nq-add のみに使用します。次に、@sec:nat-arithmetic の結果から $s(n) = n + 1$ と $n + 1 = 1 + n$ を証明します。
:::

::: exercise exr:nq-pairs-compute {level=1}
代表者を使って計算し、各結果を通常の整数または最低条件の分数として与えます。

1. $\mathbb{Z}$の$[(3, 7)] + [(5, 1)]$と$[(3, 7)] \cdot [(5, 1)]$。
2. $-[(4, 9)]$、整数 $x$ と $x + [(6, 2)] = [(1, 8)]$。
3. $\mathbb{Q}$ の $\frac23 + \frac{-1}{6}$ および $\frac{3}{-4} \cdot \frac{8}{9}$、@eq:nq-rat-ops。
4. $\frac{-4}{6}$ の逆であり、そのクラスの $(a, b)$ と $b > 0$ のペア。
:::

::: exercise exr:nq-decimals-compute {level=1 compute=true}
1. Long 除算を使用して、$\frac{1}{13}$、$\frac37$、および $\frac{1}{12}$ の小数展開を求めます。繰り返すブロックにマークを付けます。
2. $0.\overline{36}$ および $0.1\overline{6}$ は最小項の分数として書きます。
3. @sec:rationals の関数 `Expand` を使用して、$\frac{1}{q}$ のブロックに @prop:nq-decimal-repeats が許可する最大長である $q - 1$ 桁を持つ $3 \leq q \leq 50$ を持つ各 $q$ を見つけます。これらの数字の共通点は何でしょうか?
:::

::: exercise exr:nq-lean-add-assoc {level=1 lean=true}
@sec:numbers-in-lean の設定で、`MyNat` の加算が結合であることの証明を完了します。

```lean
theorem add_assoc' (a b c : MyNat) : add (add a b) c = add a (add b c) := by
  induction c with
  | zero => sorry
  | succ k ih => sorry
```

手順を @exr:nq-add-assoc の証拠と比較してください。
:::

::: exercise exr:nq-mul-comm {level=2}
@prop:nq-mul-rules の 1、3、4 を証明してください。パート 3 では、$n$ で誘導を使用し、ステップではパート 1 を使用します。
:::

::: exercise exr:nq-int-order {level=2}
整数の場合、@sec:integer-pairs のように、$[(a, b)] \leq [(c, d)]$ は $a + d \leq b + c$ を意味します。

1. 関係が明確に定義されていることを証明します。$(a, b) \sim (a', b')$ と $(c, d) \sim (c', d')$ の場合、$a + d \leq b + c$ は $a' + d' \leq b' + c'$ の場合にのみ成立します。
2. $\mathbb{Z}$ での合計注文であることを証明します。
3. $x \leq y$ はすべての整数 $x, y, w$ に対して $x + w \leq y + w$ を与えることを証明します。
:::

::: exercise exr:nq-minus-times-minus {level=2}
1. @prop:nq-int-rules のルール 1 と 2 のみを使用して、すべての整数 $x, y$ に対する $x \cdot 0 = 0$、$(-x) y = -(xy)$、および $(-x)(-y) = xy$ を証明します。
2. $\odot$ を、@prop:nq-int-rules のルール 1 と 2 が適用される $\mathbb{Z}$ の乗算とし、積の代わりに $\odot$ を使用します。 $\odot$ が、$\mathbb{N}$ のコピー上の $\mathbb{N}$ の積、つまりすべての $m, n \in \mathbb{N}$ について $m \odot n = mn$ と一致するとします。すべての整数 $x$ および $y$ に対して $x \odot y = xy$ であることを証明します。
3. パート 2 で「マイナス掛けるマイナスはプラスになる」というルールについて説明してください。
:::

::: exercise exr:nq-rat-order {level=2}
分母が正の有理数 $b, d > 0$ の場合、@sec:rationals のように、$\frac{a}{b} \leq \frac{c}{d}$ は $ad \leq bc$ を意味します。

1. 関係が明確に定義されていることを証明します。 $u \leq v$ と $w > 0$ が $\mathbb{Z}$ の $uw \leq vw$ を与えること、およびその逆を使用します。
2. $x \leq y$ から $x + w \leq y + w$ が得られ、$0 \leq x$ と $0 \leq y$ から $0 \leq xy$ が得られることを証明します。
3. $a$ と $b$ が同じ符号を持つ場合、$\frac{a}{b} > 0$ が正確に成り立つことを証明します。
:::

::: exercise exr:nq-dense {level=2}
1. $x < y$ を有理数とする。 $x < \frac{x + y}{2} < y$ を証明してください。
2. $x$ と $y$ の間には無限に多くの有理数が存在すると結論付けます。
3. 有理数 $x > 0$ が最小の正の有理数ではないことを証明します。
4. 各有理数 $x > 0$ に対して、$\frac{1}{n + 1} < x$ を持つ自然数 $n$ が存在することを証明します。
:::

::: exercise exr:nq-lean-succ-mul {level=2 lean=true}
@sec:numbers-in-lean の設定で、そこで定義されている `mul` を使用して証明を完了します。

```lean
theorem succ_mul (m n : MyNat) : mul (succ m) n = add (mul m n) n := by
  induction n with
  | zero => rfl
  | succ k ih =>
    show add (mul (succ m) k) (succ m) = add (add (mul m k) m) (succ k)
    sorry
```

`ih`、`add_succ`、`add_assoc`、`add_comm` を使用します。これは@prop:nq-mul-rulesのどの部分ですか?
:::

::: exercise exr:nq-decimals-rational {level=3}
1. $x = 0.\overline{b_1 b_2 \cdots b_l}$ とします。これは、$l$ の数字のブロックが最初の位から繰り返される 10 進数です。 $B$ を $b_1 b_2 \cdots b_l$ の桁の自然数とします。 $x = \frac{B}{10^l - 1}$ を証明してください。 @sec:rationals の例 $0.\overline{27}$ のように、その $(10^l - 1) x = B$ を使用することもできます。
2. これを $k + 1$ の位置から繰り返す 10 進数の $0.a_1 \cdots a_k \overline{b_1 \cdots b_l}$ に拡張します。
3. 実数は、小数展開が繰り返される場合にのみ有理数であると結論付けます。パート 1 の公式は $0.\overline{9}$ に対して何を与えますか?
:::

::: exercise exr:nq-gap-three {level=3}
$B = \{q \in \mathbb{Q} : q^2 < 3\}$ にしましょう。

1. 平方 3 をもつ有理数はないことを証明してください。
2. @sec:gaps-in-q のマップ $N$ に似たマップ $M(b)$ を見つけ、@eq:nq-newton を置き換える 2 つのアイデンティティを証明してください。
3. $B$ には $\mathbb{Q}$ に最小上限がないことを証明します。
4. 2から始めて$M$を3回適用します。結果は $\sqrt3$ にどの程度近いですか?
:::

::: exercise exr:nq-recursion-parameter {level=3}
$X$ を集合、$a \in X$、$h \colon \mathbb{N} \times X \to X$ を関数とします。

1. 各 $n$ に対して、$f(0) = a$ および $f(s(n)) = h(n, f(n))$ を含む関数 $f \colon \mathbb{N} \to X$ が 1 つだけ存在することを証明します。 @thm:recursion-theoremをセット$Y = \mathbb{N} \times X$、スタート$(0, a)$、ステップ$g(n, x) = (s(n), h(n, x))$に適用します。
2. パート 1 を使用して $n!$ を定義します。
3. フィボナッチ数は $F_0 = 0$、$F_1 = 1$、$F_{n + 2} = F_{n + 1} + F_n$ を満たします。 @thm:recursion-theorem がペア $(F_n, F_{n + 1})$ を与えるように、セット $Y$、スタート、ステップを選択します。
:::

::: exercise exr:nq-lean-add-cancel {level=3 lean=true}
@sec:numbers-in-lean の設定で、右側のキャンセルを証明します。

```lean
theorem add_right_cancel' (m n k : MyNat) (h : add m k = add n k) : m = n := by
  sorry
```

`k` で誘導を使用します。 Lean は、`MyNat` の定義から補題 `MyNat.succ.inj : succ a = succ b → a = b` を作成します。この補題は @def:peano-system のどの公理を表しますか?
:::

::: exercise exr:nq-peano-unique {level=4 source=dedekind1888}
$(P, z, s)$ と $(P', z', s')$ を 2 つの Peano システムとします。

1. @thm:recursion-theorem を使用して、$\varphi(z) = z'$ および $\varphi(s(n)) = s'(\varphi(n))$ を含む関数 $\varphi \colon P \to P'$ を取得します。
2. $\varphi$ が全単射であることを証明します。
3. $\varphi$ が和と積、つまり $\varphi(m + n) = \varphi(m) + \varphi(n)$ と $\varphi(mn) = \varphi(m) \varphi(n)$ を保持していることを証明します。ここで、各システムは @sec:nat-arithmetic の算術演算を持ちます。

したがって、2 つのペアノ システムは、要素の名前が異なるだけです。デデキントは 1888 年にこれを証明しました。
:::

::: exercise exr:nq-ordered-field-contains-q {level=4}
$F$ を順序付きフィールド、つまり、$x \leq y$ から $x + w \leq y + w$ が得られ、$0 \leq x$ と $0 \leq y$ から $0 \leq xy$ が得られる合計順序を持つフィールドとします。

1. $F$ で $0 < 1$ であることを証明してください。
2. $\iota(0) = 0$ と $\iota(s(n)) = \iota(n) + 1$ を使用して、再帰によって $\iota \colon \mathbb{N} \to F$ を定義します。 $\iota$ が和、積、順序を保持し、単射的であることを証明します。
3. $\iota$ を $\iota([(a, b)]) = \iota(a) - \iota(b)$ によって $\mathbb{Z}$ に拡張し、次に $\iota(\frac{a}{b}) = \iota(a) \, \iota(b)^{-1}$ によって $\mathbb{Q}$ に拡張します。両方のルールが適切に定義されていること、およびマップ $\mathbb{Q} \to F$ が単射的であり、和、積、および順序を保持していることを証明します。

したがって、順序付けされた各フィールドには、$\mathbb{Q}$ のコピーが含まれます。特に $\mathbb{R}$ はそうです。
:::

## それについて話してください

- ペアノの公理は、数値が何であるかについては何も述べていません。彼らは、数字がどのように結びついているかを言うだけです。数字の 3 は物体ですか、それとも鎖の中の場所ですか? @exr:nq-peano-unique で疑問が解決するかどうか友人と話し合ってください。
- 「マイナスかけるマイナスはプラスになる」という法則は事実として教えられることが多い。 @exr:nq-minus-times-minus の後、ペアなしで後輩にどのように説明しますか?
- 有理 $\frac12$ は、この章では無限に多くのペアのセットであり、Leanでは縮小ペアです。どちらも同じ演算を行います。どの説明が好みですか、またその理由は何ですか?
- 有理数にはギャップがありますが、実際の各測定では有理数が得られます。そもそもなぜ実数が必要なのでしょうか?賛否両論を集めます。
