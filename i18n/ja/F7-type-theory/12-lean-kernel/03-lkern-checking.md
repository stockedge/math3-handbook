---
title: 「推論、還元、定義的等価性」
---

Lean のカーネルには、互いに呼び出し合う 3 つの関数があります。1 つは式の型を推論し、1 つは式を弱頭正規形に置き、もう 1 つは定義上の同等性を決定します。これらは、第 9 章の 3 つのアルゴリズム (@alg:cic-kernel、@alg:cic-whnf、@alg:cic-defeq) に、さらに多くのリダクション、より多くの方程式、および数値のショートカットが含まれています。

## 型推論

推論は、@alg:cic-kernel と同様に、@def:lkern-expression のコンストラクターに従います。定数にはその宣言の型があり、そのレベル パラメーターは `const` ノードのレベルに置き換えられます。新しい自由変数を使用してバインダーが開かれ、その結果が再び閉じられます。アプリケーション `app f a` には、ウィークヘッド正規形の `f` のタイプ、Π タイプの $\Pi x{:}A.\,B$ が必要で、`a` のタイプは定義上 $A$ と等しい必要があります。射影 `proj S i e` は、弱頭正規形の `e` の型、構造体 `S` のパラメーターへの適用を必要とし、`S` の 1 つのコンストラクターからフィールド $i$ の型を取得します。各ローカル定義 `letE x A v b` は `v : A` をチェックして本体を処理します。ここで、$x$ は値 `v` を運ぶ新しい自由変数です。

定義的等価性のテスト内では、カーネルは型のみを必要とするため、用語が適切に型指定されていると信頼し、各引数のテストをスキップします。

## ウィークヘッド通常形

::: definition def:lkern-whnf (Weak head normal form in Lean) {lean="none: the steps for recursors, projections and literals on Lean.Expr need the full kernel environment, which is long to write"}
カーネルは、適用される最初のステップを、適用されるステップがなくなるまで繰り返すことにより、式 $e$ を弱い頭部正規形に置きます。

1. β: $(\lambda x{:}A.\,b)\,a\,\vec{c} \to b[x := a]\,\vec{c}$;
2. ζ: $(\mathrm{let}\ x : A := v;\ b)\,\vec{c} \to b[x := v]\,\vec{c}$;
3. ι: @def:indt-recursor のようなコンストラクターに適用されるリカーサー、および `Quot.lift` および `Quot.ind` (@def:lkern-quot) の計算ルール。
4. 投影: $\mathrm{proj}\,S\,i\,(S.\mathrm{mk}\,\vec{p}\,\vec{a}) \to a_i$、フィールド番号 $i$;
5. 算術: `Nat.succ`、`Nat.add`、およびリテラルに適用される @prop:lkern-nat-literals のその他の演算は、結果のリテラルに置き換えられます。
6. δ: 先頭に $c := t$ として定義された値を持つ定数 $c$ が、レベル パラメーターがインスタンス化された $t$ に置き換えられます。

メタデータは各ステップで削除されます。カーネルの関数 `whnf_core` はステップ 1 ～ 4 のみを実行します。関数 `whnf` は 6 つすべてを受け取ります。
:::

ステップ６は**δ-reduction**であり、ステップ２は**ζ-reduction**である。第9章にはβ、δ、ι(@def:cic-judgement)がありました。 Lean で新しく追加された ζ ステップは、$(\lambda x{:}A.\,b)\,v$ の β ステップですが、入力方法が 1 つ異なります。 `let` の本体では、変数 $x$ は定義上 $v$ と等しいため、本体には $x$ の値を適切に型指定する必要がある場合があります。たとえば、`let n := 2; (rfl : n = 2)` は適切に型指定されていますが、`(fun n => (rfl : n = 2)) 2` は適切に型指定されていません。これは、λ 項では `n` が値を持たない変数であるためです。

ステップ 3 では、リカーサーの大前提が最初に弱い頭部正規形式に置かれます。そこにあるリテラルはコンストラクターになります。$0$ は `Nat.zero` になり、$n + 1$ はリテラル $n$ (@prop:lkern-nat-literals) に適用される `Nat.succ` になります。

## 定義上の平等

::: definition def:lkern-defeq (The definitional equality check of Lean) {lean="none: this library has only seven examples of equations that hold by rfl, not the check itself"}
カーネルは、答えを与える次の最初のステップによって $t \equiv s$ を決定します。

1. 簡単なテスト: 同じ式、または 2 つのソート、2 つの λ 項、2 つの Π 型、または 2 つのリテラルを部分ごとに比較します。
2. $s$ が `Bool.true` で、$t$ に自由変数がない場合、$t$ の弱い頭部正規形が `Bool.true` であれば「はい」と答え、それ以外の場合は続行します。
3. δ を使用せずに両側を `whnf_core` だけ削減し、簡単なテストを繰り返します。
4. 無関連性の証明: $t$ の型が命題の場合、$t$ と $s$ の型が等しいかどうかを答えます。
5. 遅延δ: 先頭が一致するまで、両側の定義を @fig:lkern-lazy の順序で展開し、最初にリテラルの算術を試行します。
6. レベルが等しい同じ定数、同じ自由変数、または構造が等しい同じフィールドの 2 つの射影。
7. 等しいヘッドと等しい引数を持つ 2 つのアプリケーション。
8. η 関数の場合: $b$ と $f\,x$ を比較することにより、$\lambda x{:}A.\,b$ と $f$ を比較します。
9. 構造の場合は η (@prop:lkern-eta-structure)。
10. 文字列リテラルを展開して比較します。
11. $t$ の型がフィールドのない構造体の場合、型が等しい場合は「はい」と答えます。
:::

以下は、Lean 4.36.0 のファイル `type_checker.cpp` 内の関数 `is_def_eq_core` の手順を順番に示したものです。ステップ 2 は `decide` のパスです。その証明項は `Eq.refl true` に `decide p = true` 型を与え、ステップ 2 は `decide p` を最後まで計算します。ステップ 1、3、および 5 ～ 8 は、@alg:cic-defeq の作業を実行し、より高速化されています。ステップ 4、9、および 11 は新しいものです。これらは、縮約によって得られない方程式です。 Lean では、これらはすべて `rfl` で表示されます。

```lean
example : (fun x : Nat => x) 3 = 3 := rfl                -- β
example : (let y := 5; y + y) = 10 := rfl              -- ζ, then arithmetic
example : 2 + 2 = 4 := by decide                       -- step 2
example (p : Nat × Nat) : p = (p.1, p.2) := rfl        -- η for structures
example (u v : Unit) : u = v := rfl                    -- a structure with no fields
example (f : Nat → Nat) : f = fun x => f x := rfl      -- η for functions
example (p : Prop) (h1 h2 : p) : h1 = h2 := rfl        -- proof irrelevance
```

Lean 4.36.0 は各行を受け入れます。 @fig:lkern-defeq は 1 対の用語のチェックに従います。

::: figure fig:lkern-defeq {fig=f7-lkern-defeq width=1.0}
`q`を変数とした`(fun p : Nat × Nat => (p.1, p.2)) q ≡ q`のチェック。 β ステップにより、2 つの投影に適用されるコンストラクターである `(q.1, q.2)` が得られますが、`q` は弱い頭部正規形になります。 δ ステップは適用されず、ヘッドが異なるため、構造のチェックは η に達し、`q.1` と `q.1` および `q.2` と `q.2` を比較します。
:::

::: proposition prop:lkern-eta-structure (構造のη)
$S$ を構造体とします。つまり、1 つのコンストラクター $S.\mathrm{mk}$ を備え、インデックスも再帰引数も持たず、$n$ フィールドを持つ帰納型です。 $t : S\,\vec{p}$の場合、
$$ t \equiv S.\mathrm{mk}\,\vec{p}\,(\mathrm{proj}\,S\,0\,t) \dots (\mathrm{proj}\,S\,(n-1)\,t), $$ {#eq:lkern-eta-構造}
@def:lkern-defeq のチェックがそれを証明しています。 $n = 0$ の場合、$S\,\vec{p}$ の任意の 2 つの項は定義上等しいです。
:::

::: proof
右側の $s$ に電話します。 $t$ を、変数と同様に、先頭に定義がなく、コンストラクター アプリケーションもない、弱い先頭正規形式であるとします。 @exr:lkern-eta-structure-proof は他のケースを扱います。次に、カーネルは $t$ および $s$ のステップ 9 に到達します。$s$ は $n$ フィールドに適用されるコンストラクターですが、$t$ はそうではなく、比較ヘッドの前のステップが異なります。ステップ 9 では、$s$ がそのすべてのパラメーターとフィールドに適用されるコンストラクターであること、$S$ には 1 つのコンストラクターがあり、インデックスや再帰フィールドがないこと、および $t$ と $s$ の型が等しいことを確認します。どちらもタイプは $S\,\vec{p}$ です。次に、$s$ のフィールド $i$、用語 $\mathrm{proj}\,S\,i\,t$ を、同じ式である $\mathrm{proj}\,S\,i\,t$ と比較します。したがって、すべての比較が成功します。 $n = 0$ の場合、タイプが等しいため、手順 11 はすべての $t, t' : S\,\vec{p}$ に適用されます。
:::

::: lean prop:lkern-eta-structure
:::

構造に関するルール **η** は方程式 @eq:lkern-eta-structure です。これは縮小ではありません。@def:lkern-whnf のステップで $t$ が $S.\mathrm{mk}\,\vec{p}\,\dots$ に変わることも、その逆もありません。 Lean は命題の条件を尋ねます。これは、2 つのコンストラクターを持つ型、またはインデックスを持つ型の場合、方程式が false になるためです。項 `b : Bool` は、どの 1 つのコンストラクターにも等しくありません。

::: proposition prop:lkern-proof-irrelevance (カーネルにおける無関係の証明)
1. $p$ が命題であり、$h_1, h_2 : p$ である場合、@def:lkern-defeq のチェックは、$h_1$ と $h_2$ の型を推測した後、証明を見ずに、ステップ 4 で $h_1 \equiv h_2$ と答えます。
2. $h_1 : p$ と $h_2 : q$ を $p \not\equiv q$ とすると、$h_1 \not\equiv h_2$ と答えます。
:::

::: proof
ステップ 4 では、$h_1$ の型 $p$ を推論し、$p$ が命題であるかどうか、つまり、$p$ の型が `Sort 0` に帰着するかどうかを尋ねます。そうであれば、$h_2$ のタイプ $q$ に対する質問 $p \equiv q$ の答えとなり、このテストの答えは $h_1 \equiv h_2$ の答えになります。パート 1 では、$q$ は $p$ であり、簡単なテストの答えは「はい」です。パート 2 では、テストの答えは「いいえ」となり、この答えでチェックが終了します。どちらの場合も、チェックでは $h_1$ と $h_2$ は比較されません。
:::

::: lean prop:lkern-proof-irrelevance
:::

パート 1 は、カーネルから見た @prop:univ-irrelevance です。 `Acc` が大幅に削除されるため、このルールにより定義上の等価性が決定不能になります ([@carneiro2019])。そのため、Leanのチェックは健全ですが完全ではありません (@sec:cic-limits)。

## 高さによる遅延展開

ステップ 5 の両側の先頭に定義がある場合、カーネルはどちらを展開するかを選択する必要があります。 @def:lkern-environmentのヒントを読み取ります。両方が規則的な場合は、高さの高い方を最初に展開します。高さが等しく、両側が同じ頭を持っている場合、最初に引数を比較し、これが失敗した場合にのみ両方を展開します。ヒント `abbrev` を含む定義は通常の定義の前に展開され、すべての定理を含むヒント `opaque` を含む定義はその後に展開されます。これは @alg:cic-defeq のルール、ステップ 3 です。

このルールはヒューリスティックです。つまり、より高い高さの定義は、より低い高さの定義から構築されるため、最初にそれを展開すると、2 つの側面がより似たものになります (@fig:lkern-lazy)。 δ ステップでは定義上の同等性が保たれるため、別の順序でも同じ答えが得られますが、はるかに多くのステップが必要になる可能性があります。

::: figure fig:lkern-lazy {fig=f7-lkern-lazy width=1.0}
`two := twice s z` による 2 つのチェックの高さによる遅延展開。左側は `two ≡ s (s z)` です。右側は先頭に定義がないため、カーネルは `two`、次に `twice` を展開し、2 つの β ステップを作成します。右側は `two ≡ twice s z`: 左側の方が高さがあるため、`two` が最初に展開されます。この場合、双方の頭は同じ `twice` であり、議論は等しいため、`twice` が展開されることはありません。
:::

## リテラルと算術

::: proposition prop:lkern-nat-literals (Literals and arithmetic in the kernel) {lean="none: the statement is about the checks of the kernel on literals, which a statement in Lean cannot express"}
$s$ のコード ポイント $c$ の `Char.ofNat c` リストのリテラル `natVal n` を $\mathrm{Nat.succ}^n\,\mathrm{Nat.zero}$ として読み取り、`strVal s` を `String.ofList` として読み取ります。次に:

1. リテラルは `Nat` または `String` 型を持ち、リカーサまたはプロジェクションがコンストラクタを必要とする場合、カーネルはそれをこの用語に変換します。
2. 2 つのリテラル $a$ と $b$ では、カーネルは `Nat.add a b` を、バイナリの数値に基づいて計算された結果のリテラルに置き換えます。 `Nat.succ a`、`Nat.sub`、`Nat.mul`、`Nat.div`、`Nat.mod`、`Nat.gcd`、`Nat.beq`、`Nat.ble`、`Nat.land`、`Nat.lor`、`Nat.xor`、`Nat.shiftLeft`、`Nat.shiftRight`、および`Nat.pow`;
3. パート 2 の各置換では、置換を行わずにルール内で置換される用語と定義上等しい用語が与えられます。
:::

::: proof
パート 1 と 2 では、カーネルの関数 `infer_lit`、`nat_lit_to_constructor`、`string_lit_to_constructor`、および `reduce_nat` について説明します。パート 3 では、2 番目の引数の再帰によって定義された `Nat.add` を取り上げます: $a + 0 = a$ および $a + \mathrm{succ}\,b = \mathrm{succ}\,(a + b)$。 $b$ では $\mathrm{Nat.add}\,a\,b \equiv \mathrm{succ}^{a+b}\,\mathrm{zero}$ を帰納法で示します。定義は `Nat` (@prop:indt-compile) のリカーサにコンパイルされます。 $b = 0$ の場合、δ、β、ι ステップにより $a$ が得られます。 $b + 1$ の場合、同じ手順で $\mathrm{succ}\,(\mathrm{Nat.add}\,a\,b)$ が得られ、帰納法仮説によりこれは $\mathrm{succ}\,(\mathrm{succ}^{a+b}\,\mathrm{zero})$ になります。 `Nat.mul`、`Nat.pow`、`Nat.beq` は同様に構造再帰によって定義され、同じ帰納法が適用されます。 `Nat.div` および `Nat.mod` は、被除数より大きい燃料引数で再帰し、誘導は燃料で実行されます。 `Nat.gcd` は十分に根拠のある再帰によって定義され、帰納法はその尺度に基づいて実行されます。 δ ステップは `Acc.rec` に達します。その大前提は、その中の定理が展開されると `Acc.intro` に還元される閉じた証明です。カーネルは同じ値をバイナリで計算するため、各置換はリダクションと一致します。
:::

パート 3 は、`Init` の定義に関する定理であり、カーネルはそれをチェックしません。`reduce_nat` のコードは、定義が計算するものを計算するために信頼されています。ゲインは大きく、40 桁の数値の単項項には少なくとも $10^{39}$ の記号が含まれます。 `Nat.log2` などの他の操作にはショートカットがなく、展開されます。

::: check chk:lkern-checking
1. @def:lkern-defeq のどのステップが `rfl` によって `(fun x : Nat => x) 3 = 3` を証明しますか? `(p.1, p.2) = p` が `p : Nat × Nat` であることを証明するのはどれですか?
2. カーネルが @prop:lkern-proof-irrelevance の 2 つの証明を比較しないのはなぜですか?
:::
