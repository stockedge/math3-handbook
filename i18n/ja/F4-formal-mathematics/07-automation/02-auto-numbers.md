---
title: 数字
---

紙の証明には「$2^{10} = 1024$だから」とか「97が素数だから」と書かれて続きます。 Lean では、`1024` などの数値は他の用語と同様に用語であり、数値の方程式には証明が必要です。このセクションでは、そのような証明を計算する戦術と、整数に対する線形算術を決定する `omega` について説明します。

## ノルム番号

戦術 `norm_num` は、算術演算を使用して数値から構築された式を、意味のある任意の型で評価します。

```lean
example : (2 : ℝ) ^ 10 = 1024 := by norm_num
example : (3 : ℚ) / 4 + 1 / 4 = 1 := by norm_num
example : (17 : ℤ) ∣ 289 := by norm_num
example : Nat.Prime 97 := by norm_num
example : ¬ Nat.Prime 91 := by norm_num
```

計算の各ステップを補題で証明し、ゼロの後続としてではなく、マシンが格納する数値を使用して計算します。カーネルにはこれらの数値に対する高速な組み込み操作が組み込まれているため、証明のチェックも高速です。 Mathlib には、より多くの関数の拡張機能が追加されています。 `Nat.Prime` の場合、拡張機能は証明付きで 1 より大きい数値の最小係数を計算します。この因数が数値そのものである場合、その数値は素数になります。 $91 = 7 \cdot 13$ の場合、係数は 7 です。この拡張機能を使用すると、`norm_num` は、セクション 7.6 の作業の尺度である 1000 ハートビートの制限内で、本書のサーバー上で 1 000 003 が素数であることを証明しました。

`norm_num` は、simp セットを使用して `simp` も実行するため、`x + 0 * 3 = x` など、数値と変数が混在する多くのゴールを閉じます。 `simp` と同様に、さらに補題を与えるには、`norm_num [h]` を使用します。

## 決める

セクション 4.7 はクラス `Decidable` に該当しました。 `Decidable p` のインスタンスは、`p` の証明または `¬ p` の証明を返すアルゴリズムです。戦術 `decide` は、このアルゴリズムをカーネルで実行します。答えが「true」の場合、`p` の証明は次の結果になります。

```lean
example : 2 ^ 10 = 1024 := by decide
example : ∀ n < 10, n * n < 100 := by decide
example : Nat.Prime 97 := by decide
```

2 番目の目標は、制限された範囲にわたって定量化し、インスタンスは 10 個のケースを 1 つずつチェックします。カーネルは定義を展開することによって計算を行うため、速度が遅く、`decide` は限界で停止します。 `Nat.Prime 1009` の場合、`maximum recursion depth has been reached` で失敗しました。バリアント `decide +kernel` は、エラボレータによる最初の評価をスキップし、カーネルに直接問い合わせます。無制限の`Nat.Prime 1009`を証明しました。数値が大きい場合は、`norm_num` の方が優れたツールです。

`decide` には、自由変数のない目標と、決定可能なインスタンスが必要です。 `ℝ` 型の自由変数を持つゴールには、次のいずれもありません。

```text
example (x : ℝ) : x ^ 2 = 4 → x = 2 := by decide
error: Expected type must not contain free variables
  x ^ 2 = 4 → x = 2
```

2 つの戦術は、自動化の 2 つのアイデアを示しています。 `norm_num` は補題から段階的に証明を構築します。 `decide` は、正しさが定理であるアルゴリズムを実行します。カーネルは定理があるため、その結果を信頼します。次の定義は 2 番目のアイデアをカバーします。

::: definition def:auto-decision-procedure (Decision procedure) {lean="none: a notion about algorithms and classes of statements, not one declaration"}
ステートメントのクラスの **意思決定手続き** は、クラスのステートメントを受け取り、有限のステップを経た後に停止し、ステートメントが true の場合に正確に「true」と答えるアルゴリズムです。 Lean では、決定手順は、「true」と答えた場合に証明を返す戦術でもあります。
:::

## オメガ

戦術 `omega` は、`ℕ` と `ℤ` に対して線形演算を決定します。その目標と仮説は、整変数の一次式間の方程式、不等式、定数による割り算です。一次式は、定数と変数の合計です。 `omega` は、定数によって `/` と `%` を認識し、ゼロで停止する `ℕ` の減算も認識します。

```lean
example (n : ℕ) (h : n % 2 = 1) : (n + 1) % 2 = 0 := by omega
example (a b : ℕ) (h : a ≤ b) : b - a + a = b := by omega
example (a b : ℕ) (h : a - b = 3) : a = b + 3 := by omega
example (x y : ℤ) (h1 : 2 * x + 3 * y = 7) (h2 : x - y = 1) : x = 2 := by omega
example (x : ℤ) (h : 3 * x = 5) : False := by omega
```

最後の目標は、$x = 5/3$ である `ℚ` では false ですが、`ℤ` では true であり、`omega` は違いを知っています。 `ℕ` の減算 `b - a` の場合、`omega` は $a \le b$ と $b < a$ のケースに分割されます。ここで、`b - a` は $b - a$ または $0$ です。

`omega` が失敗すると、読み取れる仮説は満たすが、目標は満たさない変数の値が出力されます。 2 つの変数の各積、または線形ではない他の項は、`omega` のアトム、つまり何も知らない新しい変数です。ここでは、そのような原子として `a * b` を読み取ります。

```text
example (a b : ℕ) (h : a * b = 6) : a ≤ 6 := by omega
error: omega could not prove the goal:
a possible counterexample may satisfy the constraints
  c ≥ 7
where
 c := ↑a
```

`ℝ` では、`omega` は何も読み取らず、`No usable constraints found` となります。実数については、7.4 項の `linarith` を使用します。

整数の線形演算には決定手順があります。これは古い論理定理です。

::: proposition prop:auto-presburger (Presburger) {lean="none: a theorem about a first-order theory; its proof by quantifier elimination belongs to F8"}
変数から構築される整数、定数 $0$ および $1$、加算、次数 $<$、および論理接続詞と量化子に関する一次ステートメントの決定手順があります。 2 つの変数の乗算は許可されません。
:::

Presburger は 1929 年に、量化子を [@presburger1929] を 1 つずつ削除することで証明しました。乗算では、F2 が述べ、F5 が証明する不完全性定理により、決定手順は存在しません。 `omega` は、証明で一般的な量化子を含まないステートメントを処理します。セクション 7.6 は、Leanの `omega` がこれらすべてをまだ決定していないことを示しています。

## キャスト

番号 `n : ℕ` と番号 `(n : ℤ)` は別の用語です。 2つ目は`n`から`ℤ`へのキャストで、ゴール表示には`↑n`と書かれています。プルーフは `ℕ`、`ℤ`、`ℚ`、`ℝ` の間を頻繁に移動し、キャストが他の戦術の邪魔になります。戦術 `push_cast` は、`Nat.cast_add` などの補題を使用してキャストを内側に移動し、キャストが変数上に配置されるようにします。

```lean
example (n : ℕ) : ((n + 1 : ℕ) : ℤ) = (n : ℤ) + 1 := by push_cast; ring
```

戦術 `norm_cast` はそれらを外側に移動し、`exact_mod_cast h` はキャストのみが異なる仮説 `h` でゴールを閉じます。

```lean
example (a b : ℕ) (h : (a : ℤ) + 2 = b) : a + 2 = b := by exact_mod_cast h
example (a b : ℕ) (h : a + 2 = b) : (a : ℝ) + 2 = b := by exact_mod_cast h
```

`ℕ` から `ℤ` へのキャストでは、加算と乗算が維持されます。減算は異なります。`((5 - 7 : ℕ) : ℤ)` は $-2$ ではなく、$0$ です。したがって、`push_cast` は、$b \le a$ を証明できる場合にのみ、キャストを `a - b` に移動します。仮説を与えるか、自然数の引き算の規則を知っている `omega` を使用します。

```lean
example (a b : ℕ) (h : b ≤ a) : ((a - b : ℕ) : ℤ) = (a : ℤ) - (b : ℤ) := by push_cast [h]; ring
example (a b : ℕ) (h : b ≤ a) : ((a - b : ℕ) : ℤ) = (a : ℤ) - (b : ℤ) := by omega
```

`[h]` がないと、`push_cast` は `a - b` でキャストを離れ、`ring` はゴール `↑(a - b) = ↑a - ↑b` で失敗します。

::: check chk:auto-numbers
1. `decide` は `Nat.Prime 97` を証明するのに、`Nat.Prime 1009` で停止するのに、`norm_num` は両方を証明するのはなぜですか?
2. `omega` は `∀ x : ℤ, 2 * x ≠ 1` を証明しますか?それは`(x : ℤ) * x ≥ 0`を証明しますか？なぜ？
3. `((a - b : ℕ) : ℤ) = (a : ℤ) - (b : ℤ)` はすべての `a b : ℕ` に当てはまりますか?
:::
