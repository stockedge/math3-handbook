---
title: 演習
---

::: exercise exr:div-gcd-by-hand {level=1}
各ペアについて、@alg:euclid を使用して gcd を計算し、拡張アルゴリズムを使用して $ax + by = \gcd(a, b)$ を使用して整数 $x$ および $y$ を見つけます。それぞれの答えを確認してください。

1. $a = 84$、$b = 60$。
2. $a = 1001$、$b = 221$。
3. $a = 377$、$b = 233$。 (これらはフィボナッチ数です。割り算を数えます。)
:::

::: exercise exr:div-division-practice {level=1}
1. $(a, b) = (47, 6)$、$(-47, 6)$、$(0, 6)$、$(6, 47)$の$b$で割った商と余りを求めます。
2. $b < 0$ には、$a = qb + r$ および $0 \leq r < \lvert b \rvert$ を備えた固有の $q$ および $r$ があります。これを @thm:division-algorithm から証明し、$a = 47$ と $b = -6$ の $q$ と $r$ を求めます。
:::

::: exercise exr:div-true-false {level=1}
本当か嘘か? @def:divides のそれぞれの真のステートメントを証明し、それぞれの偽ステートメントに対する反例を示します。

1. $a \mid b$ の場合、整数 $c$ ごとに $a \mid bc$ になります。
2. $a \mid b + c$ の場合は、$a \mid b$ または $a \mid c$。
3. $a \mid b$ と $c \mid d$ の場合は、$ac \mid bd$。
4. $a \mid c$ と $b \mid c$ の場合は、$ab \mid c$。
5. $a^2 \mid b^2$の場合は$a \leq b$。
:::

::: exercise exr:div-bases-convert {level=1}
1. 2進数、5進数、16進数で100と書きます。
2. $(2101)_3$、$(777)_8$、$(BEEF)_{16}$ を 10 進数に変換します。
3. $(1011)_2 + (111)_2$ を基数 2 で加算し、キャリーを含めて桁ごとに加算し、基数 10 で合計を確認します。
:::

::: exercise exr:int-order-proofs {level=1}
@def:integers と @def:int-order の規則から、@prop:int-order-rules のパート 1、2、および 4 を証明します。
:::

::: exercise exr:div-gcd-scaling {level=2}
$a$ と $b$ を両方とも 0 ではなく整数とし、$d = \gcd(a, b)$ とします。

1. 各整数 $k \geq 1$ に対して $\gcd(ka, kb) = k \gcd(a, b)$ であることを証明します。 @thm:bezout および @cor:div-divides-gcd を使用します。
2. $\gcd(a/d, b/d) = 1$ を証明してください。
3. Euclid のアルゴリズムを使用せずに、パート 1 で $\gcd(4200, 3600)$ を計算します。
:::

::: exercise exr:div-fibonacci-coprime {level=2}
$F_n$ を @def:fibonacci のフィボナッチ数とします。

1. 各 $n \geq 1$ について $\gcd(F_{n+1}, F_n) = 1$ であることを帰納法で証明します。
2. @alg:euclid が、各 $n \geq 1$ のペア $(F_{n+2}, F_{n+1})$ に対して正確に $n$ の除算を行うことを証明します。
:::

::: exercise exr:div-remainders {level=2}
1. 各奇数の整数を 2 乗すると、8 で割った余りが 1 になることを証明します。
2. $n^3 - n$ が各整数 $n$ について、$n \bmod 6$ の場合によって、または @cor:div-coprime-product のより短い引数によって、6 で割り切れることを証明します。
3. $8k + 7$ という形式の整数は 3 つの平方の和にならないことを証明してください。 (まず 8 で割った余りを求めます。)
:::

::: exercise exr:div-gcd-sum {level=2}
すべての整数 $a$、$b$、$k$ について $\gcd(a, b) = \gcd(a, b + ka)$ であることを証明します。次に、整数 $n \geq 1$ ごとに $\gcd(n, 2n + 1)$ と $\gcd(2n + 1, 3n + 1)$ を計算します。
:::

::: exercise exr:div-lean-division {level=2 lean=true}
Leanでは、商と整数の余りは `a / b` と `a % b` です。 Mathlib は `Int.mul_ediv_add_emod a b : b * (a / b) + a % b = a`、`Int.emod_nonneg a : b ≠ 0 → 0 ≤ a % b`、`Int.emod_lt_of_pos a : 0 < b → a % b < b` を証明します。それらを使用して、@thm:division-algorithm の半分の存在を証明します。

```lean
theorem div_alg (a b : ℤ) (hb : 0 < b) :
    ∃ q r : ℤ, a = q * b + r ∧ 0 ≤ r ∧ r < b := by
  sorry
```

`refine ⟨a / b, a % b, ?_, ?_, ?_⟩`で証人を与え、`linear_combination`で最初のゴールを閉じます。
:::

::: exercise exr:div-steps-compute {level=2 compute=true}
@sec:gcd の Go 関数 `GCD` を使用します。これも分割数を返します。

1. 各 $n \leq 100$ について、$a > b \geq 1$ と $a \leq n$ のペアの最大の除算数を見つけ、それが @fig:gcd-steps-cost のようにフィボナッチ数で正確に上昇することを確認します。
2. $N = 100$、1000、10000 のすべてのペア $1 \leq b < a \leq N$ の平均分割数を求めます。$N$ ではどのように増加しますか?
3. $a = 10^{18}$ の場合、アルゴリズムで可能な限り多くの除算が行われる $b < a$ を見つけ、@prop:div-euclid-halving の範囲と比較します。
:::

::: exercise exr:div-lame {level=3}
この演習はラメの定理を証明します。 $F_n$ をフィボナッチ数とします。

1. @alg:euclid が $a > b \geq 1$ のペアで $n \geq 1$ の除算を行うとします。 $n$ で $b \geq F_{n+1}$ と $a \geq F_{n+2}$ であることを帰納法で証明します。
2. $n \geq 2$ に $F_{n+5} > 10 F_n$ を使用して、分割数が $b$ の小数桁数の最大 5 倍であることを示します。
:::

::: exercise exr:div-all-solutions {level=3}
$a$ と $b$ を両方とも 0 ではなく整数とし、$d = \gcd(a, b)$ と $(x_0, y_0)$ を $ax + by = c$ の 1 つの整数解とします。

1. 整数解がまさに $x = x_0 + (b/d) t$、$y = y_0 - (a/d) t$ と $t \in \mathbb{Z}$ のペアであることを証明します。 @exr:div-gcd-scaling および @lem:div-coprime-divides を使用します。
2. $3x + 5y = 1$ と $252x + 198y = 36$ のすべての整数解を求めます。
3. $x, y \geq 0$ または $7x + 11y = 100$ を含むすべての解を検索します。
:::

::: exercise exr:div-gcd-of-powers {level=3}
1. $m = qn + r$ の場合、整数 $s$ の場合は $2^m - 1 = (2^n - 1) \cdot s + (2^r - 1)$ であることを証明します。
2. Euclid の指数アルゴリズムに従って、$m, n \geq 1$ の $\gcd(2^m - 1, 2^n - 1) = 2^{\gcd(m, n)} - 1$ を推定します。
3. $\gcd(2^{36} - 1, 2^{24} - 1)$ を計算します。
:::

::: exercise exr:div-balanced-ternary {level=3}
負の整数も含めた各整数 $n$ が、$n \neq 0$ の場合は $d_i \in \{-1, 0, 1\}$ の場合と $d_k \neq 0$ の場合は $n = \sum_{i=0}^{k} d_i 3^i$ として正確に 1 つの方法で記述できることを証明します。 $0, 1, 2$ の代わりに、剰余 $-1, 0, 1$ を使用して除算アルゴリズムを使用します。このフォームに 10 と $-10$ を書きます。これらの表現は、2 つの皿を備えた天秤で 1、3、9、27 グラムの重さの物体の重量を量ることについて何を示していますか?
:::

::: exercise exr:div-lean-gcd {level=3 lean=true}
これは、Leanにおける Euclid のアルゴリズムと、それが停止することを証明したものです。呼び出しごとに 2 番目の引数が減少します。

```lean
def euclidGcd (a b : ℕ) : ℕ :=
  if h : b = 0 then a else euclidGcd b (a % b)
termination_by b
decreasing_by exact Nat.mod_lt a (Nat.pos_of_ne_zero h)

#eval euclidGcd 252 198   -- 18

theorem euclidGcd_eq_gcd (a b : ℕ) : euclidGcd a b = Nat.gcd a b := by
  sorry
```

定義 `induction a, b using euclidGcd.induct` に従う帰納法によって定理を証明します。 2 番目のケースでは、Mathlib の @lem:gcd-step の形式である `Nat.gcd_rec`、および `Nat.gcd_comm` を使用します。 `decreasing_by` 行は @thm:euclid-algorithm のどの部分を証明しますか?
:::

::: exercise exr:div-frobenius {level=4 source=ramirezalfonsin2005}
$a$ および $b$ を $a, b \geq 2$ と互いに素な整数とする。自然数 $n$ は、@ex:ind-stamps の $a$ および $b$ セントの切手と同様に、自然数 $x$ および $y$ を持つ $n = ax + by$ の場合に支払われます。

1. $ab - a - b$ が支払われないことを証明します。
2. 各 $n > ab - a - b$ が支払われることを証明します。整数の $ax + by = n$ の解から開始し、@exr:div-all-solutions を使用して $x$ を $0 \leq x < b$ の範囲に移動します。
3. 正確に $(a - 1)(b - 1)/2$ の自然数は支払われないことを証明してください。 $n$ を $ab - a - b - n$ とペアリングします。
:::

## それについて話してください

- @def:integers のルールは有理数にも当てはまります。 $\mathbb{Q}$ の除算アルゴリズムと gcd で何が問題になっているのでしょうか?
- @thm:bezout の証明は、$x$ と $y$ が存在することを示し、拡張アルゴリズムはそれらを見つけます。あなたはどちらの証明を好みますか?なぜ数学者は両方の証明を望むのでしょうか?
- なぜコンピューターは数値を 10 進数ではなく 2 進数で保存するのでしょうか?この章の 10 進法のアルゴリズムでは何が変わるでしょうか?
- @prop:div-euclid-halving はせいぜい $2 \log_2 a$ 程度の除算を与え、ラメの定理はより良い限界を与えます。数値の大きさではなく、桁数に応じてコストが増加することがなぜ重要なのでしょうか?
