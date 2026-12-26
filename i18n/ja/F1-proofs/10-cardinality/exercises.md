---
title: 演習
---

::: exercise exr:card-explicit-bijections {level=1}
各セットのペア間の全単射を与え、その逆を与えます。 2 つの関数が互いに逆であることを確認します。

1. $\mathbb{N}$と$\{5, 6, 7, \dots\}$。
2. $\mathbb{N}$ と $\mathbb{N}$ の 3 の倍数のセット $\{0, 3, 6, 9, \dots\}$。
3. $\mathbb{Z}$ と奇数の整数のセット。
4. $[0, 1]$と$[2, 5]$。
5. $\{1, 2, 3\} \times \{1, 2\}$と$\{1, 2, 3, 4, 5, 6\}$。
:::

::: exercise exr:card-finite-or-not {level=1}
各セットが有限であるか、可算無限であるか、不可算であるかを決定します。可能な場合は、その章の結果とともに、短い理由を述べてください。

1. $\{n \in \mathbb{N} \mid n^2 < 1000\}$。
2. 素数のセット。
3. $[0, 1]$ の有理数のセット。
4. $[0, 1]$ の無理数のセット。
5. $\mathcal{P}(\{1, 2, \dots, 10\})$。
6. a から z までの文字の有限長のすべての単語のセット。
7. $\mathcal{P}(\mathbb{N})$。
:::

::: exercise exr:card-pairing-compute {level=1 compute=true}
$\pi(m, n) = T(m + n) + n$ を @prop:card-pairing と $T(d) = d(d + 1)/2$ のカントールペアとします。

1. Compute $\pi(5, 2)$ and $\pi(0, 10)$.
2. 50 と 1000 の位置にあるペアを見つけます。
3. $T(d) \leq p$ が $2d + 1 \leq \sqrt{8p + 1}$ の場合にのみ成り立つことを証明します。場所 $p$ の対角は $d = \big\lfloor (\sqrt{8p + 1} - 1)/2 \big\rfloor$ であると結論付けます。ここで、$\lfloor x \rfloor$ は最大 $x$ までの最大の整数です。
4. この式を使って $\pi$ の逆数を計算するプログラムを作成してください。丸め誤差が入らないように、Go の `math/big` や Python の `math.isqrt` などの整数の平方根を使用します。 $p = 0, 1, \dots, 10^5$ の @alg:pairing または `Unpair` に対してテストします。
:::

::: exercise exr:card-pigeonhole-apply {level=1}
鳩の巣原理 (@cor:card-pigeonhole) を使用します。ハトと各部分の穴に名前を付けます。

1. 367 人の各グループで、同じ誕生日を持つ人が 2 人います。
2. $\{1, 2, \dots, 10\}$ から 6 つの異なる番号を選択します。そのうち 2 つの合計が 11 であることを証明します。
3. 5 つの整数のうち、2 つは 4 の倍数の差を持ちます。
4. $\{1, 2, \dots, 100\}$ から 51 個の異なる番号を選択します。そのうちの 2 つが連続していることを証明してください。
:::

::: exercise exr:card-diagonal-list {level=1}
0 と 1 のシーケンスのリストは次のように始まります。各シーケンスの最初の 5 つの項のみが表示されます。

| | | | | | |
| --- | --- | --- | --- | --- | --- |
| $f(0)$ | 0 | 0 | 0 | 0 | 0 |
| $f(1)$ | 1 | 1 | 1 | 1 | 1 |
| $f(2)$ | 0 | 1 | 0 | 1 | 0 |
| $f(3)$ | 1 | 0 | 1 | 0 | 1 |
| $f(4)$ | 1 | 1 | 0 | 0 | 1 |

1. @thm:cantor-diagonal のシーケンス $d$ の最初の 5 項を書き込みます。
2. 各 $k \leq 4$ について、$d$ が $f(k)$ と異なる最初の場所を見つけます。
3. 友人は $d$ を新しい最初の行としてリストに追加し、他の行を下に移動します。新しいリストにはすべてのシーケンスが含まれていますか?説明する。
:::

::: exercise exr:card-lean-pigeonhole {level=1 lean=true}
Mathlib を使用した Lean で証明を完了します。

```lean
example (f : Fin 10 → Fin 9) : ∃ x y, x ≠ y ∧ f x = f y := by
  sorry
```

@sec:cardinality-in-lean の補題を使用します。 10 羽のハトと 9 穴について、このステートメントが何を意味するかを言葉で言います。
:::

::: exercise exr:card-finite-subsets {level=2}
$F$ を $\mathbb{N}$ の有限部分集合の集合とする。

1. 有限集合 $S \subseteq \mathbb{N}$ の場合、$b(\varnothing) = 0$ を使用して $b(S) = \sum_{n \in S} 2^n$ とします。 $b(\{0, 2, 3\})$ を計算し、$b(S) = 100$ との集合 $S$ を求めます。
2. $b \colon F \to \mathbb{N}$ が全単射であることを証明します。 (基数 2 の数値を記述してください。)
3. $\mathbb{N}$ の無限のサブセットのセットは数えられないと結論付けます。
:::

::: exercise exr:card-interval-bijection {level=2}
1. $x \mapsto \frac{x}{1 - x}$ が $(0, 1)$ から $(0, \infty)$ への全単射であることを証明し、その逆関数を求めます。
2. $x \mapsto \frac1x$ が $(0, 1)$ から $(1, \infty)$ への全単射であることを証明します。
3. $\mathbb{R}$ から $(0, \infty)$ への全単射を行います。
4. パーツ 1 と 3 および @prop:card-equinumerous-equivalence を使用して、@ex:card-interval-line とは異なる $(0, 1) \approx \mathbb{R}$ の 2 番目の証明を行います。
:::

::: exercise exr:card-union-finite {level=2}
1. $A$ および $B$ を、$\lvert A \rvert = m$ および $\lvert B \rvert = n$ との素の有限集合とする。 $A \cup B$ から $\{1, \dots, m + n\}$ までの全単射を構築し、$\lvert A \cup B \rvert = m + n$ を結びます。
2. 有限集合 $A$ および $B$ について、$\lvert A \cup B \rvert = \lvert A \rvert + \lvert B \rvert - \lvert A \cap B \rvert$ であることを証明します。 (素セット $A$ と $B \setminus A$ の和集合として $A \cup B$ を記述します。)
3. $\lvert B \rvert$ の帰納法によって $\lvert A \times B \rvert = \lvert A \rvert \cdot \lvert B \rvert$ を証明します。
:::

::: exercise exr:card-equinumerous-power {level=2}
$h \colon A \to B$ を全単射とします。

1. $S \mapsto h(S)$ が $\mathcal{P}(A)$ から $\mathcal{P}(B)$ への全単射であることを証明します。 (その逆を求めてください。)
2. $(a, a') \mapsto (h(a), h(a'))$ が $A \times A$ から $B \times B$ への全単射であることを証明します。
3. $\mathcal{P}(\mathbb{Q}) \approx \mathcal{P}(\mathbb{N})$ と $\mathbb{Q} \times \mathbb{Q} \approx \mathbb{N}$ と結論付けます。
:::

::: exercise exr:card-calkin-wilf-compute {level=2}
@fig:calkin-wilf-tree の Calkin-Wilf ツリーを使用します。

1. 5 番目のレベルの 16 個の分数を左から右に書きます。
2. $\frac ab$ の親は、$a < b$ の場合は $\frac{a}{b - a}$、$a > b$ の場合は $\frac{a - b}{b}$ です。理由を説明し、$\frac37$ の親をルートまでたどります。
3. ルートから $\frac37$ までのパスを L (左の子) と R (右の子) に単語として書きます。 L を 0、R を 1 として、単語を基数 2 の数値として読み取ります。左側の 0 から数えて、レベル内の $\frac37$ の位置と比較します。
4. $\frac37$ は、すべての正の有理数のリストの中で 1 から数えてどの位置に表示されますか?
:::

::: exercise exr:card-irrationals-uncountable {level=2}
1. 無理数の集合 $\mathbb{R} \setminus \mathbb{Q}$ が不可算であることを証明してください。 (もし数えられるとしたら、@prop:card-union-two は $\mathbb{R}$ について何と言いますか?)
2. $(a, b)$ と $a < b$ の各区間に数え切れないほど多くの無理数が含まれていることを証明します。
3. 実数がゼロではない整数係数を持つ多項式の根である場合、実数は代数的であり、それ以外の場合は超越的です。 @exr:card-algebraic-countableの結果を仮定します。超越数が存在することを証明してください。
:::

::: exercise exr:card-no-universal-set {level=2}
すべてのセットを要素として含むセット $V$ があるとします。

1. $\mathcal{P}(V) \subseteq V$ を証明してください。
2. 包含 $\mathcal{P}(V) \to V$ を使用して、$V$ から $\mathcal{P}(V)$ への全射関数を構築します。
3. @thm:cantor-power-set で、そのようなセット $V$ は存在しないと結論付けます。
4. パート 2 の射影に対するカントールの定理の証明の集合 $D$ を書き、それをラッセルの集合 @thm:russell と比較してください。
:::

::: exercise exr:card-lean-cantor {level=2 lean=true}
@sec:cardinality-in-lean の証明 `diagonal` は、`ℕ` の代わりに任意の型で機能します。証明を完了してください:

```lean
example {α : Type} (f : α → α → Bool) : ¬ Function.Surjective f := by
  intro hf
  obtain ⟨a, ha⟩ := hf (fun x => !f x x)
  sorry
```

次に、$\alpha = \mathbb{N}$ の場合、この結果が @thm:cantor-diagonal である理由、および $\alpha$ の場合、それが @thm:cantor-power-set の形式である理由を説明してください。
:::

::: exercise exr:card-closed-open-interval {level=3}
1. $[0, 1]$ から $(0, 1)$ への全単射を行います。 (ヒルベルトのホテルのゲストが移動するにつれてポイント $0, 1, \frac12, \frac13, \frac14, \dots$ を移動し、他のすべてのポイントを修正します。)
2. $[0, 1)$ から $(0, 1)$ への全単射を行います。
3. $A$ を無限集合とし、$a \in A$ とします。 $A$ には可算無限のサブセットがあると仮定します。 $A \setminus \{a\} \approx A$ を証明してください。
:::

::: exercise exr:card-functions-uncountable {level=3}
$\mathbb{N}^{\mathbb{N}}$ を $\mathbb{N}$ から $\mathbb{N}$ までのすべての関数のセットとします。

1. 対角論法によって、$\mathbb{N}^{\mathbb{N}}$ が不可算であることを証明します。 (リスト $f_0, f_1, \dots$ から、$g(n) \neq f_n(n)$ を使用して $g$ を構築します。)
2. $\{0, 1\}^{\mathbb{N}}$ からの注入で 2 番目の証明を与えます。
3. 厳密に増加する関数の集合 $\mathbb{N} \to \mathbb{N}$ が不可算であることを証明します。 (このような関数を値のセットに関連付けて、@exr:card-finite-subsets を使用します。)
4. ある時点から 0 になる関数 $\mathbb{N} \to \mathbb{N}$ の集合が可算であることを証明します。
:::

::: exercise exr:card-infinite-countable-subset {level=3}
$A$ を無限集合とする。

1. $A$ の要素の単射シーケンス $a_0, a_1, a_2, \dots$ を構築します。$a_0 \in A$ を選択し、$A \setminus \{a_0, \dots, a_n\}$ で $a_{n+1}$ を選択します。このセットが空にならない理由を説明してください。
2. $A$ には可算無限のサブセットがあると結論付けます。パート 1 ではどの公理が使用されますか?
3. $A$ がそれ自体の適切なサブセットと等価であることを証明します。 (ヒルベルトのホテルのように、各 $a_n$ を $a_{n+1}$ に移動します。) これは、@prop:card-finite-proper-subset の逆です。
:::

::: exercise exr:card-divisor-pigeonhole {level=3}
$n \geq 1$ とし、$\{1, 2, \dots, 2n\}$ とは異なる番号 $n + 1$ を選択します。

1. 選択した各数値を $2^k m$ として書き込みます ($k \in \mathbb{N}$ と $m$ は奇数)。 $m$ はいくつの値を取ることができますか?
2. 選択した数値の 1 つが別の数値を割ることを証明します。
3. $n$ 数値が十分ではないことを示します。$\{1, \dots, 2n\}$ 内で、いずれも他を割らない $n$ 数値を見つけます。
4. 選択した 2 つの数値に 1 より大きい公約数がないことを証明します。
:::

::: exercise exr:card-lean-odd {level=3 lean=true}
@sec:cardinality-in-lean の `evenEquiv` に従い、$\mathbb{N}$ と奇数の自然数の間の全単射を完了します。

```lean
def oddEquiv : ℕ ≃ {n : ℕ // Odd n} where
  toFun n := ⟨2 * n + 1, odd_two_mul_add_one n⟩
  invFun m := m.1 / 2
  left_inv n := by
    sorry
  right_inv m := by
    sorry
```

Mathlib では、`Odd n` は `∃ k, n = 2 * k + 1` を意味します。 `(oddEquiv 4).1` と `oddEquiv.symm ⟨11, by decide⟩` を手動で計算し、`#eval` で確認します。
:::

::: exercise exr:card-algebraic-countable {level=4 source=cantor1874}
実数がゼロではない整数係数を持つ多項式の根である場合、実数は代数的です。 1874 年、カントールは代数的数が可算集合を形成することを証明し、超越数 [@cantor1874] が存在するという新しい証明を発見しました。

1. $k \geq 1$ 次数の多項式が最大 $k$ の実根を持つことを証明します。 (因数定理を使用します: $p(r) = 0$ の場合、次数 $k - 1$ の多項式 $q$ の場合は $p(x) = (x - r) q(x)$。)
2. @ex:card-polynomials と @prop:card-countable-union を使用して、代数的数のセットが可算であることを証明します。
3. カントールは多項式のリストを使用しませんでした。彼は、$c_k \neq 0$ を含む各多項式 $c_0 + c_1 x + \dots + c_k x^k$ に高さ $N = k + \lvert c_0 \rvert + \lvert c_1 \rvert + \dots + \lvert c_k \rvert$ を与えました。各 $N$ について、高さ $N$ を持つ多項式は有限個のみであることを証明し、この事実を使ってパート 2 の 2 番目の証明を行います。
4. 高さ 3 までの多項式と、それが与える代数を列挙してください。
:::

::: exercise exr:card-plane-line {level=4 source=cantor1878}
1877年、カントールは正方形には一辺以上の点がないことを発見し、デデキントに「私はそれを見たが、私はそれを信じない」と手紙を書いた。彼は 1878 年 [@cantor1878] にその証明を発表しました。 $Q = (0, 1) \times (0, 1)$にしましょう。

1. $(0, 1)$から$Q$に注射します。
2. 各 $x \in (0, 1)$ は、9 で終わらない 10 進数の $0.x_1 x_2 x_3 \dots$ としてのみ記述します。 $g(x, y) = 0.x_1 y_1 x_2 y_2 x_3 y_3 \dots$ とします。$x$ と $y$ の数字が交互になります。 $g$ が $Q$ から $(0, 1)$ への注入であることを証明します。
3. $g$ が全射的ではないことを証明します。 ($0.191919\dots$という数字を見てください。)
4. $Q \approx (0, 1)$ と結論付け、次に $\mathbb{R} \times \mathbb{R} \approx \mathbb{R}$ と結論付けます。
:::

## それについて話してください

- ヒルベルトのホテルは満室だが、それでも新しい客を受け入れている。ここで有限集合のどの性質が失敗するかを友人に説明し、@sec:finite-sets で有限集合の動作が異なる場所を見つけてください。
- ガリレオは 1638 年に平方数がすべての数と対になることができることを発見し、「より少ない」、「等しい」、「より多く」は無限集合には当てはまらないと結論付けました。カントールはその言葉を守り、新たな意味を与えました。どちらが正しかったのか、そして「同じサイズ」の適切な定義が何をすべきかをパートナーと話し合ってください。
- ほとんどの実数には有限の記述がありません (@sec:diagonal-argument)。このような数字は、$\sqrt 2$ や $\pi$ と同じ意味で存在しますか?証明における「存在」が何を意味するかについて話します。
- 連続体仮説は、通常の公理から証明することも反駁することもできません。それは本当ですか、それとも嘘ですか、それとも質問は空ですか?ビューごとに引数を収集します。
