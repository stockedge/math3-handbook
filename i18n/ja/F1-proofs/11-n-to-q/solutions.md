---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:nq-peano
1. いいえ。開始 1 は $1 = 0 + 1$ 以降のステップの値であるため、公理 2 は失敗します。帰納公理も失敗します。集合 $\{1, 2, 3, \dots\}$ には 1 が含まれており、ステップの下で閉じられていますが、それは $\mathbb{N}$ のすべてではありません。このステップは単射的であるため、公理 1 が成り立ちます。
2. $n$ から $s(n)$ のステップ内。 $(s(n), y)$ に等しい $(s(m), g(w))$ のペアには $s(m) = s(n)$ があり、単射により $m = n$ が得られます。次に、$n$ の値は単一なので、$w = x$ と $g(w) = g(x)$ になります。
3. $f(n) = 5 + 3n$: $f(0) = 5$、および $f(n + 1) = f(n) + 3$。
:::

::: answer chk:nq-arith
1. $2 \cdot 2 = 2 \cdot s(1) = 2 \cdot 1 + 2 = (2 \cdot 0 + 2) + 2 = (0 + 2) + 2$。次は$0 + 2 = s(0 + 1) = s(s(0 + 0)) = s(s(0)) = 2$。最後は$2 + 2 = s(2 + 1) = s(s(2 + 0)) = s(s(2)) = s(3) = 4$。
2. 導入ステップの最後のステップでは、$s(k + m) = s(k) + m$。
3. $m + n = m + n$ は、$m \leq m + n$ と $k = n$ を示します。そして、@lem:nq-add-left のパート 1 による $n = 0 + n$、つまり $0 \leq n$。
:::

::: answer chk:nq-int
1. $[(1 \cdot 5 + 4 \cdot 2, \; 1 \cdot 2 + 4 \cdot 5)] = [(13, 22)]$、つまり $-9$ です。 $[(1, 4)] = -3$、$[(5, 2)] = 3$、$(-3) \cdot 3 = -9$を確認してください。
2. $x = [(a, b)]$ にしましょう。次に$-x = [(b, a)]$と$-(-x) = [(a, b)] = x$。
3. テスト $a \leq c$ は明確に定義されていません。 $(0, 0)$ と $(1, 1)$ のペアはどちらも 0 のクラスに属します。0 をそれ自体と比較します。 $(1, 1)$ と $(0, 0)$ のペアでは、テストで $1 \leq 0$ が読み取られますが、これは false です。 $(0, 0)$ と $(0, 0)$ のペアでは、$0 \leq 0$ と読み取られますが、これは当てはまります。したがって、答えはペアによって異なります。テスト $a + d \leq b + c$ は違いを比較しますが、それらはペアに依存しません。
:::

::: answer chk:nq-rat
1. $2 \cdot 2 = 4$ と $(-4) \cdot (-1) = 4$ なので、$(2, -4) \sim (-1, 2)$。最下位の項は $(-1, 2)$、数値は $-\frac12$ です。
2. $\frac12 + \frac13 = \frac{1 \cdot 3 + 2 \cdot 1}{2 \cdot 3} = \frac56$。 $\frac23 \cdot \frac94 = \frac{18}{12} = \frac32$。
3. 剰余 2 からサイクルを開始します。数字は $2, 8, 5, 7, 1, 4$ で、その後剰余 2 が戻ります。つまり、$\frac27 = 0.\overline{285714}$。
:::

::: answer chk:nq-gap
1. $N(\frac32) = \frac{9/4 + 2}{3} = \frac{17}{12}$、および$\left(\frac{17}{12}\right)^2 = \frac{289}{144} > \frac{288}{144} = 2$。
2. パート 3. その証明では、平方 2 を持たない上限がないことを使用します。新しいセットでは、上限 2 には平方 4 (定義の境界) があるため、どちらの証明も当てはまりません。 $N$ を置き換えるマップ $\frac{b^2 + 4}{2b}$ は 2 対 2 を送信し、それより小さい境界は与えません。
3. 数値 1 は上限です。 $b < 1$ にしましょう。この場合、$\frac{b + 1}{2}$ はセット内にあり、$b$ より大きいため、$b$ は上限ではありません。したがって、1 が最小の上限です。各 $q < 1$ では、番号 $\frac{q + 1}{2}$ の方が大きな要素であるため、セットには最大の要素はありません。
:::

::: answer chk:nq-reals
1. 完全性。 2 未満の平方を持つ有理数の集合 $A$ は上に制限されており、$\mathbb{Q}$ (@prop:rationals-gap) には最小上限がありません。
2. カット$\{q \in \mathbb{Q} : q < \frac12\}$。
3. $n$ が 9 の十進数は $1 - 10^{-n}$ です。したがって、$0.999\ldots$ は、各 $n$ に対して少なくとも $1 - 10^{-n}$、最大で 1 です。各 $n$ に対して $d \leq 10^{-n}$ を持つ実数 $d \geq 0$ は 0、つまり $1 - 0.999\ldots = 0$ です。
:::

::: answer chk:nq-lean
1. 公理 1 は、後継写像が単射的であることを示しています。`succ n = succ m` から、`n = m` が得られます。
2. 目標は`add (succ m) (succ k) = succ (add m (succ k))`です。書き換え `add_succ` により左側が `succ (add (succ m) k)` に変更され、仮説 `ih` が適用されます。
3. `2` と出力されます。商 $10/(-4)$ は、最低条件では $-5/2$ です。分母の型が `ℕ` であるため、符号は分子に入ります。
:::

## ソリューション

::: solution exr:nq-peano-or-not
1. はい。ステップ $x \mapsto 2x$ は単射的であり、$2x = 1$ には 2 のべき乗の解がありません。 1 を含み、2 倍で閉じられるセットには、$\mathbb{N}$ の $n$ に対する帰納法により、各 $n$ の $2^n$ が含まれます。
2. いいえ、$0 = s(-1)$ なので Axiom 2 は失敗します。帰納公理は失敗します。$\mathbb{N}$ には 0 が含まれており、$s$ では閉じられますが、$\mathbb{N} \neq \mathbb{Z}$ では閉じられます。ステップは単射的です。
3. いいえ。ステップは単射的であり、$n + 2 \geq 2$ なので 0 は値ではありません。帰納公理は失敗します。偶数には 0 が含まれており、$s$ で閉じられます。
4. いいえ、$s(0) = 0$ なので Axiom 2 は失敗します。他の 2 つの公理も成り立ちます。
5. いいえ。公理 2 は $s(0) = 1$ であるため失敗し、帰納公理は $\{1, 2, 3, \dots\}$ に 1 が含まれており、$s$ で閉じられているため失敗します。ステップは単射的です。
:::

::: solution exr:nq-compute-recursion
1. $2 + 3 = s(2 + 2) = s(s(2 + 1)) = s(s(s(2 + 0))) = s(s(s(2))) = s(s(3)) = s(4) = 5$。同様に、$3 \cdot 2 = 3 \cdot 1 + 3 = (3 \cdot 0 + 3) + 3 = (0 + 3) + 3 = 3 + 3$、$3 + 3 = s(s(s(3))) = 6$。
2. $f(0) = 3$、$f(1) = 9$、$f(2) = 81$、$f(3) = 6561$。一般に、$f(n) = 3^{2^n}$: これは、$n = 0$ および $f(n + 1) = \left(3^{2^n}\right)^2 = 3^{2^{n + 1}}$ にも当てはまります。
3. 値は交互に表示されます: $0, 1, 0, 1, \dots$。 $k$、$f(2k) = 0$、$f(2k + 1) = 1$ の帰納法により。つまり、奇数 $n$ は、正確には $f(n) = 1$ になります。
:::

::: solution exr:nq-add-assoc
$k$ と $m$ を修正し、$n$ で誘導を使用します。 $n = 0$の場合: $(k + m) + 0 = k + m = k + (m + 0)$。 $(k + m) + j = k + (m + j)$ と仮定します。それから
$$ (k + m) + s(j) = s((k + m) + j) = s(k + (m + j)) = k + s(m + j) = k + (m + s(j)) , $$
@eq:nq-add、帰納仮説、および @eq:nq-add を 2 回実行します。ルール $n + 1 = s(n)$ は、@sec:nat-arithmetic のように、@eq:nq-add の $n = 0$ のケースです。そして@lem:nq-add-leftによる$1 + n = s(0) + n = s(0 + n) = s(n)$。
:::

::: solution exr:nq-pairs-compute
1. $[(3, 7)] + [(5, 1)] = [(8, 8)] = 0$。 $[(3, 7)] \cdot [(5, 1)] = [(15 + 7, \; 3 + 35)] = [(22, 38)] = -16$。チェック：$(-4) \cdot 4 = -16$。
2. $-[(4, 9)] = [(9, 4)] = 5$。そして$x = [(1, 8)] + [(2, 6)] = [(3, 14)] = -11$。チェック：$-11 + 4 = -7$。
3. $\frac23 + \frac{-1}{6} = \frac{2 \cdot 6 + 3 \cdot (-1)}{18} = \frac{9}{18} = \frac12$。 $\frac{3}{-4} \cdot \frac89 = \frac{24}{-36} = -\frac23$。
4. 逆は $\frac{6}{-4}$、$(6, -4) \sim (-3, 2)$ です。したがって、その逆は $-\frac32$ です。
:::

::: solution exr:nq-decimals-compute
1. $\frac{1}{13} = 0.\overline{076923}$、$\frac37 = 0.\overline{428571}$、$\frac{1}{12} = 0.08\overline{3}$。
2. $0.\overline{36} = \frac{36}{99} = \frac{4}{11}$。 $x = 0.1\overline{6}$ の場合: $10x = 1.\overline{6} = 1 + \frac23 = \frac53$、つまり $x = \frac16$。
3. $q = 7, 17, 19, 23, 29, 47$。どれもプライムです。各ブロックの長さは、$q$ が 2 と 5 以外の素数の場合、$q - 1$ を分割し、これらの素数でブロックができるだけ長いものになります。
:::

::: solution exr:nq-lean-add-assoc
```lean
theorem add_assoc' (a b c : MyNat) : add (add a b) c = add a (add b c) := by
  induction c with
  | zero => rfl
  | succ k ih => rw [add_succ, add_succ, add_succ, ih]
```

`zero` の場合、両側が `add a b` に減算され、`rfl` がこれをチェックします。 `succ k` の場合、@exr:nq-add-assoc の証明での @eq:nq-add の 3 回の使用と同様に、3 回の書き換えによって各 `succ` が外側に移動されます。そして`ih`がゴールを閉める。
:::

::: solution exr:nq-mul-comm
パート 1. 最初の $0 \cdot n = 0$、帰納法: $0 \cdot 0 = 0$、および $0 \cdot s(k) = 0 \cdot k + 0 = 0 + 0 = 0$。次の $s(m) \cdot n = mn + n$ は、$n$ の帰納法です。 $n = 0$ の場合、両側は 0 です。$s(m) \cdot k = mk + k$ と仮定します。それから
$$ s(m) \cdot s(k) = s(m) \cdot k + s(m) = (mk + k) + s(m) = s(mk + k + m) , $$
そして$m \cdot s(k) + s(k) = (mk + m) + s(k) = s(mk + m + k)$。加算は可換かつ結合的であるため、この 2 つは一致します。最後は$1 \cdot n = s(0) \cdot n = 0 \cdot n + n = n$。

パート 3. $n$ の導入。 $n = 0$ の場合: パート 1 による $m \cdot 0 = 0 = 0 \cdot m$。$mk = km$ と仮定します。続いて、パート1による$m \cdot s(k) = mk + m = km + m = s(k) \cdot m$。

パート 4. $n$ の導入。 $n = 0$ の場合、両側は 0 です。$(km)j = k(mj)$ と仮定します。次に、パート 2 による $(km) \cdot s(j) = (km)j + km = k(mj) + km = k(mj + m) = k(m \cdot s(j))$。
:::

::: solution exr:nq-int-order
$\mathbb{N}$ では、$x + t \leq y + t$ は $x \leq y$ を与えます。$y + t = (x + t) + k$ から、キャンセルすると $y = x + k$ を与えます。

1. $a + b' = a' + b$ と $c + d' = c' + d$ とし、$a + d \leq b + c$ とします。 $b' + c'$ を両側に追加します。
$$ (a + b') + (d + c') \leq (b + c) + (b' + c') . $$
左側は$(a' + b) + (c + d') = (a' + d') + (b + c)$です。 $b + c$ をキャンセルして $a' + d' \leq b' + c'$ を取得します。逆も役割が入れ替わった場合と同じです。
2. 反射的: $a + b \leq b + a$。非対称: $a + d \leq b + c$ と $c + b \leq d + a$ は $a + d = b + c$ となり、$(a, b) \sim (c, d)$ となります。推移: $a + d \leq b + c$ と $c + f \leq d + e$ を追加し、$c + d$ をキャンセルして、$a + f \leq b + e$ を取得します。合計: $a + d$ と $b + c$ は、$\mathbb{N}$ と同等です。
3. $x = [(a, b)]$、$y = [(c, d)]$、$w = [(e, f)]$とします。クレームは $(a + e) + (d + f) \leq (b + f) + (c + e)$ で、$a + d \leq b + c$ に $e + f$ を追加したものです。
:::

::: solution exr:nq-minus-times-minus
1. $x \cdot 0 = x(0 + 0) = x \cdot 0 + x \cdot 0$。 $-(x \cdot 0)$ を両側に追加すると、$0 = x \cdot 0$ になります。次に$(-x)y + xy = (-x + x)y = 0 \cdot y = 0$。 $v$ と $u + v = 0$ は、$v = v + (u + (-u)) = (v + u) + (-u) = -u$ なので、$-u$ になります。つまり$(-x)y = -(xy)$。次に、ルールを 2 回使用して $(-x)(-y) = -(x(-y)) = -(-(xy)) = xy$、@chk:nq-int となります。
2. パート 1 の証明ではルール 1 と 2 のみが使用されるため、$\odot$ にも当てはまります。各整数は、$m$ または $-m$ と $m \in \mathbb{N}$ (@prop:int-from-pairs) です。 $m, n \in \mathbb{N}$の場合:
$$ (-m) \odot n = -(m \odot n) = -(mn) = (-m)n, \qquad (-m) \odot (-n) = m \odot n = mn = (-m)(-n) , $$
と同様に$m \odot (-n) = m(-n)$。
3. 通常のルールに従い、$\mathbb{N}$ の積を拡張する $\mathbb{Z}$ の乗算は、$(-1)(-1) = 1$ を与える必要があります。このルールは分配法則によって強制法されたものであり、慣例ではありません。
:::

::: solution exr:nq-rat-order
1. 4 つの分母すべてが正の $(a, b) \sim (a', b')$ および $(c, d) \sim (c', d')$ とします。 $ad \leq bc$ と仮定します。 $b'd' > 0$ を乗算し、$ab' = a'b$ と $cd' = c'd$ を使用します。
$$ a'd' \cdot bd = (ab') \, d d' \leq (cd') \, b b' = b'c' \cdot bd . $$
$bd > 0$ なので、$a'd' \leq b'c'$ になります。逆も同様です。
2. $x = \frac{a}{b}$、$y = \frac{c}{d}$、$w = \frac{e}{f}$ と $b, d, f > 0$、および $ad \leq bc$ とします。次に、$x + w = \frac{af + be}{bf}$ と $y + w = \frac{cf + de}{df}$、そして
$$ (af + be) \, df = ad f^2 + bdef \leq bc f^2 + bdef = bf \, (cf + de) . $$
次に、$0 \leq \frac{a}{b}$は$0 \cdot b \leq 1 \cdot a$、つまり$a \geq 0$を意味します。 $a, c \geq 0$ の場合は、$xy = \frac{ac}{bd}$ と $ac \geq 0$ および $bd > 0$。
3. $b > 0$ の場合、パート 2 により、$a > 0$ のときに正確に $\frac{a}{b} > 0$ になります。 $b < 0$ の場合、$\frac{a}{b} = \frac{-a}{-b}$ を書き込みます。これは、$-a > 0$、つまり $a < 0$ のときに正確に正になります。
:::

::: solution exr:nq-dense
1. $x < y$ から、$x$ を加算し、次に $y$ を加算して、$2x < x + y < 2y$ を取得します。 $\frac12 > 0$を掛けます。
2. $m_1$ を $x$ と $y$ の平均とし、$m_{k + 1}$ を $x$ と $m_k$ の平均とします。次に、$x < \dots < m_3 < m_2 < m_1 < y$、つまり $m_k$ という数字はすべて異なり、$x$ と $y$ の間にあります。
3. $x > 0$ にしましょう。パート 1 を $0 < x$ に適用すると、$0 < \frac{x}{2} < x$ が得られます。したがって、$\frac{x}{2}$ はより小さい正の有理数です。
4. $x = \frac{a}{b}$ を $a, b \geq 1$ と書きます。 $n = b$ を取得してください。次に、$b < a(b + 1)$から$\frac{1}{b + 1} < \frac{a}{b}$です。
:::

::: solution exr:nq-lean-succ-mul
```lean
theorem succ_mul (m n : MyNat) : mul (succ m) n = add (mul m n) n := by
  induction n with
  | zero => rfl
  | succ k ih =>
    show add (mul (succ m) k) (succ m) = add (add (mul m k) m) (succ k)
    rw [ih, add_succ, add_succ, add_assoc, add_assoc, add_comm k m]
```

`ih` と `add_succ` を 2 回使用した後の目標は `succ (add (add (mul m k) k) m) = succ (add (add (mul m k) m) k)` です。 `add_assoc` を 2 回使用すると、両側が再グループ化され、`add_comm k m` はそれらを同等にします。これは、@prop:nq-mul-rules のパート 1 の 2 番目のルールです。
:::

## ヒント

::: hint exr:nq-decimals-rational
1. $l$ の位置を移動すると、$10^l x = B + x$ になります。
2. $y = 10^k x - A$ とします。ここで、$A$ は、$a_1 \cdots a_k$ の数字を持つ数字です。すると、$y$は最初から繰り返すので、$x = \frac{A + y}{10^k}$となります。
3. 1 つの方向はパート 2、もう 1 つは @prop:nq-decimal-repeats です。式により $0.\overline{9} = \frac{9}{9} = 1$ が得られ、これは @chk:nq-reals と一致します。
:::

::: hint exr:nq-gap-three
1. @thm:no-rational-square-two の証明に従ってください。 $a^2$ を 3 で割ると、$a$ を 3 で割ります。剰余 0、1、2 を確認します。
2. $M(b) = \frac{b^2 + 3}{2b}$、$M(b)^2 - 3 = \left(\frac{b^2 - 3}{2b}\right)^2$ および $b - M(b) = \frac{b^2 - 3}{2b}$。
3. 証明のパート 2 では、$p = \frac{3}{M(q)} = \frac{6q}{q^2 + 3}$ を使用し、2 の代わりに境界のある 3 を使用します。
4. $2 \mapsto \frac74 \mapsto \frac{97}{56} \mapsto \frac{18817}{10864}$。$3 \cdot 10^{-9}$ から $\sqrt3$ 内にあります。
:::

::: hint exr:nq-recursion-parameter
1. $F \colon \mathbb{N} \to Y$ を定理の関数とします。 $F(n)$ の最初のエントリが $n$ であることを帰納法によって証明し、$f(n)$ をその 2 番目のエントリとする。一意性を高めるために、2 番目の解 $f'$ は関数 $n \mapsto (n, f'(n))$ を与え、これは $F$ と同じ再帰を満たします。
2. $a = 1$と$h(n, x) = s(n) \cdot x$。
3. $Y = \mathbb{N} \times \mathbb{N}$、スタート $(0, 1)$、ステップ $g(u, v) = (v, u + v)$。
:::

::: hint exr:nq-lean-add-cancel
これが証拠です:

```lean
theorem add_right_cancel' (m n k : MyNat) (h : add m k = add n k) : m = n := by
  induction k with
  | zero => exact h
  | succ j ih =>
    apply ih
    exact MyNat.succ.inj h
```

このステップでは、`h` は `succ (add m j) = succ (add n j)` と言い、`MyNat.succ.inj` は `succ` を削除します。補題は、後続の @def:peano-system の公理 1 の単射です。
:::

::: hint exr:nq-peano-unique
1. $X = P'$、$a = z'$、$g = s'$ で定理を使用します。
2. 単射: $n$ の帰納法によって、$\varphi(m) = \varphi(n)$ がすべての $m$ に対して $m = n$ を与えることを証明します。 $m$ で @lem:nq-zero-or-successor を使用し、2 番目のシステムの公理 1 と 2 を使用します。全射: $\varphi$ の画像には $z'$ が含まれており、$s'$ の下で閉じられます。
3. $n$ の誘導: $\varphi(m + s(n)) = s'(\varphi(m + n)) = s'(\varphi(m) + \varphi(n)) = \varphi(m) + s'(\varphi(n)) = \varphi(m) + \varphi(s(n))$。製品も合計と同じように進みます。
:::

::: hint exr:nq-ordered-field-contains-q
1. $1 < 0$ の場合、$-1$ を追加すると $0 < -1$ となり、$0 \leq (-1)(-1) = 1$ となり、$1 < 0$ と矛盾します。
2. $\iota(m + n) = \iota(m) + \iota(n)$ を帰納法で証明し、次に $\iota(mn) = \iota(m)\iota(n)$ と $\iota(n) \geq 0$ を証明します。 $m < n$の場合は$n = m + s(k)$、$\iota(n) = \iota(m) + \iota(k) + 1 > \iota(m)$となります。
3. $a + d = b + c$なら$\iota(a) + \iota(d) = \iota(b) + \iota(c)$、つまり$\iota(a) - \iota(b) = \iota(c) - \iota(d)$。 $ad = bc$ と $b, d \neq 0$ の場合、$\mathbb{Z}$ の単射により $\iota(b), \iota(d) \neq 0$、$\iota(a)\iota(b)^{-1} = \iota(c)\iota(d)^{-1}$ となります。
:::
