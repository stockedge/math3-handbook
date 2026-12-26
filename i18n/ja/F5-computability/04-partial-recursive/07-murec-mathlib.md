---
title: 「Mathlibのモデル」
---

Lean 証明者 [@mathlib2026] の数学ライブラリである Mathlib は、マシンではなく部分再帰関数に基づいて計算能力を構築します。このセクションでは、その定義を章と照らし合わせて読んでいきます。以下の名前は、ボリュームの Mathlib に対して `#check` でチェックされました。

## 部分的な値

部分関数には、値が欠落している可能性があることを示す方法が必要です。 Mathlib はタイプ `Part α` を使用します。つまり、要素は命題 `Dom` であり、`Dom` の証明が与えられた場合に、その値が値とともに存在することを示します。部分関数 `ℕ →. ℕ` は関数 `ℕ → Part ℕ` であり、`x ∈ f n` は、`f n` が値 `x` で定義されていることを示します。これは第 1 章の $f(n) \downarrow$ と $f(n) = x$ です。命題 `Dom` は決定可能である必要はありません。また、それを検索する関数の場合はそうではありません。これが部分関数のポイントです。

検索は`Nat.rfind : (ℕ →. Bool) → Part ℕ`です。その値は、`true ∈ p n` を含む最小の `n` で、`p m` が定義され、すべての `m < n` に対して `false` (述語 `p` に対して @def:murec-minimization) になります。定義の 2 つの半分は、定理 `Nat.rfind_spec` (値がテストに合格)、および `Nat.rfind_min` (それより小さい数値がテストに合格) です。

## クラス

`Nat.Partrec : (ℕ →. ℕ) → Prop` は、1 つの引数の部分再帰関数のクラスです。第 3 章のように、いくつかの引数は `Nat.pair` のペアによって 1 つにパックされます。その 8 つのルールは次のとおりです。

- `zero`、`succ`、`left`、`right`、`(Nat.unpair n).1` と `(Nat.unpair n).2` のペアの半分。
- `pair`: `f` および `g` からの関数 `n ↦ Nat.pair (f n) (g n)`。
- `comp`: `f` および `g` からの関数 `n ↦ f (g n)`。
- `prec`: `Nat.pair a (Nat.pair y h)` にステップが適用された、ペアの後半のプリミティブ再帰。
- `rfind`: `Nat.rfind` で `f (Nat.pair a n)` の最初のゼロを検索します。

したがって、投影は `left` と `right` から構築され、いくつかの関数を含む合成は `pair` から構築されます。クラスは @def:murec-partial-recursive のクラスで、ペアリングを通じて読み取られます。 `Nat.Partrec'` は、この章の規則に近い規則 (すべての基本的な再帰関数、合成、および最初に検索変数を使用した合計関数の検索) で、$k$ 引数のベクトルを処理します。これには、部分関数に対する原始帰納のルールがなく、`Nat.Partrec'.part_iff` は、$\mathbb{N}$ にコーディングされた任意の型のバージョンである `Partrec` と同じ関数を提供することを証明しています。合計関数は `Computable f` を取得します。これは、部分関数として見た `f` が `Partrec` であり、`Primrec` が第 3 章のプリミティブ再帰クラスであることを示しています。

## プログラミング言語としてのコード

`Nat.Partrec.Code` タイプは用語をデータにします。そのコンストラクターは上記のルール: `zero`、`succ`、`left`、`right`、`pair`、`comp`、`prec`、および `rfind'` で、指定された番号から開始する検索です。関数 `Code.eval : Code → ℕ →. ℕ` はコードの意味を示し、`Code.exists_code` は、あるコード `c` の `f = Code.eval c` のときに `Nat.Partrec f` が正確に当てはまることを示します。したがって、`Code` は部分再帰関数用のプログラミング言語であり、インタプリタとして `eval` を使用します。 @prop:rgm-numbering がレジスタ プログラムに番号を付けるのと同様に、関数 `Code.encodeCode` はコードに番号を付けます。

@fig:murec-code-tree はコード `prec Code.id (comp succ (comp right right))` を描画します (`Code.id = pair left right`)。入力 `Nat.pair a n` では、`a` から開始し、$n$ の各ステップで $1$ を追加して、$a + n$ を計算します。 `encodeCode` の下の番号は $1\,215\,777\,621$ です。

::: figure fig:murec-code-tree {fig=f5-murec-code-tree width=1.0}
ツリーとしての `Nat.Partrec.Code` のコード `prec Code.id (comp succ (comp right right))`。ベースの `Code.id = pair left right` が `a` に適用されて返されます。このステップでは、`Nat.pair a (Nat.pair y h)` の右半分 (`h`) の右半分を読み取り、$1$ を追加します。 `Nat.pair 3 4` = $19$ では、$7$ となります。各ノードの横には、`encodeCode` の下にその番号があります: ルートの $1$、$2$、$3$、$48$、$66$、$17\,434$、および $1\,215\,777\,621$。
:::

関数 `Code.evaln : ℕ → Code → ℕ → Option ℕ` は、@alg:murec-eval のバジェットを持つエバリュエーターです。 `evaln k c n` は、`n` での `c` の実行が予算 `k` 内で終了する場合は `some x`、それ以外の場合は `none` です。 Mathlib のバジェットは呼び出しの入力も制限しており、`k` 未満に抑える必要があります。定理 `evaln_sound` と `evaln_complete` は、一部の `k` については `evaln k c n = some x`、`evaln_mono` のときは `x ∈ eval c n` となり、より大きな予算が答えを維持することを示しています。 `Nat.pair 3 4` 上の @fig:murec-code-tree のコードの場合、予算 $1\,000$ は `none` を与え、$2\,000$ は `some 7` を与えます。ステップは `Nat.pair 3 (Nat.pair 3 6)` = $1\,524$ で呼び出され、予算はそれを超える必要があります。

## 証明が章にどのように続くか

定理 `Code.primrec_evaln` は、予算、コード、入力の関数として、`evaln` が原始帰納的であることを示しています。これは、@thm:murec-step-primitive と述語 $T$ の役割です。つまり、制限された実行は基本的な帰納的であり、予算を超えた制限のない検索では、すべての部分的な再帰関数が得られます。インタプリタ自体が部分帰納的であるという Mathlib の証明である定理 `Code.eval_part` は、このように `evaln` を通過するため、第 6 章の意味での普遍関数となります。

用語からマシンへのもう一方の方向は、`Turing.PartrecToTM2.tr_eval` です。コードを複数のスタックを持つマシンにコンパイルし、コードが定義されたときにマシンが `eval` の値で停止することを証明します。そのコードは `Turing.ToPartrec.Code` のコードであり、ペアではなく数値のリストのバリアントであるため、`Nat.Partrec.Code` 自体ではなく、わずかに異なる言語の @thm:murec-recursive-computable の類似物です。

::: check chk:murec-mathlib
1. `Code.eval Code.id (Nat.pair 5 2)`とは何ですか？
2. `Nat.Partrec` のどのルールがこの章の構成 $g \circ (f_1, f_2)$ をどのように置き換えますか?
3. 値が定義されているにもかかわらず、@fig:murec-code-tree のコードで `Nat.pair 3 4` で `evaln 20` が `none` になるのはなぜですか?
:::
