---
title: 「正規化と正統性」
---

正規化は、帰納型の閉項が何であるか、つまり引数に適用されるコンストラクターであることも示します。 `Nat` の場合は数字です。このセクションでは、第 9 章の微積分についてこれを証明し、Leanの公理がどのようにそれを破るかを示します。

## 正規性

$\mathrm{Nat.succ}$ の $k$ コピーを使用して、数字 $\mathrm{Nat.succ}\,(\cdots(\mathrm{Nat.succ}\,\mathrm{Nat.zero}))$ を $\underline{k}$ と書き込みます。

::: definition def:tstr-canonicity (正規性)
型理論は、各閉じた項 $t : \mathrm{Nat}$ が定義上、数値 $\underline{k}$ と等しい場合、`Nat` に対して **正準性** を持ちます。より一般的には、$T$ 型の各閉じた項が定義上、引数に適用される $T$ のコンストラクターと等しい場合、帰納型 $T$ の正規性があります。
:::

::: lean def:tstr-canonicity
:::

正規性では、関数 $f : \mathrm{Nat} \to \mathrm{Nat}$ はプログラムです。リダクションは $f\,\underline{k}$ の数字を見つけます。

::: theorem thm:tstr-canonicity (Canonicity of the calculus of Chapter 9) {lean="none: the proof needs the strong normalization of the calculus, which is not yet in Lean"}
環境に公理がない @thm:cic-sn の微積分では、各閉項 $t : \mathrm{Nat}$ は定義上、正確に 1 つの数値に等しくなります。
:::

::: proof
@thm:cic-sn により、$t$ は閉じた正規形 $t'$ に縮小されます。 @thm:cic-subject-reduction、$t' : \mathrm{Nat}$ による。形状補題を示します。型が帰納型である閉じた正規項 $u$ $T$ は、引数に適用される $T$ のコンストラクター $c$ です。証明は、$u$ のサイズに関する帰納法によって行われます。

$u = h\,a_1 \cdots a_k$ と書きます。$h$ はアプリケーションではありません。 $u$ が閉じているため、先頭の $h$ は変数ではありません。それらのタイプはソートであるため、これはソートまたは Π タイプではありません。 $u$ の型はソートまたは Π 型であるため、これは帰納型ではありません。@thm:cic-confluence のパート 1 では $T$ と変換できません。これは λ ではありません。$k > 0$ の場合、$u$ は β-redex であり、$k = 0$ の場合、$u$ の型は Π 型であり、@thm:cic-confluence のパート 1 によって $T$ と変換できません。 δ ステップが適用されるため、これは定義ではありません。また、公理が存在しないため、公理でもありません。 $h$ がリカーサ $T'.\mathrm{rec}$ の場合、すべての引数が与えられるまでその型は Π 型であるため、大前提 $a_j$ が存在します。誘導型の閉じた正規項であり、$u$よりも小さい。帰納法により、これは引数に適用されるコンストラクターであるため、正規性に反して ι ステップが $u$ に適用されます。したがって、$h$ はコンストラクターです。

$T = \mathrm{Nat}$ の場合、$t' = \mathrm{Nat.zero}$ または $t' = \mathrm{Nat.succ}\,a$ ($a$ は `Nat` 型の閉じた正規項)。サイズから帰納すると、$t'$ という数字になります。 2 つの異なる数値は別個の正規形であるため、@thm:cic-confluence では定義上は等しくありません。
:::

同じ証明は、第 3 章で単純型付けされた微積分 (@prop:cuho-disjunction) について見つけた、閉じた証明の特性を示します。 $A \vee B$ のクローズドプルーフは $\mathrm{Or.inl}\,a$ または $\mathrm{Or.inr}\,b$ に正規化されるため、$A$ または $B$ はクローズドプルーフを持ちます。これが論理和の性質です。 $\exists n : \mathrm{Nat},\ P\,n$ の閉じた証明は $p : P\,m$ で $\mathrm{Exists.intro}\,m\,p$ に正規化され、$m$ は正規性により数値 $\underline{k}$ になります。これは存在特性です。存在ステートメントの閉じられた証明には証人が含まれており、計算によってそれが見つかります。

## Leanの公理

Lean は、`propext`、`Quot.sound`、`Classical.choice` (@sec:lkern-axioms) という 3 つの公理をカーネルに追加します。公理は、約定の規則を持たない定数です。したがって、上記の証明は 1 つのステップで失敗します。つまり、先頭の $h$ は公理になる可能性があります。公理を頭に持つ項は通常であり、形状補題はその項には当てはまりません。

::: proposition prop:tstr-choice-breaks-canonicity (The axioms of Lean break canonicity) {lean="none: the statement is about the definitional equality that Lean checks, which a statement in Lean cannot express"}
Leanとその公理では、`Nat` 型のこれらの閉じた項は、定義上は数値と等しくありません。

1. `Classical.choice ⟨0⟩`、ここで `⟨0⟩ : Nonempty Nat`;
2. `@Eq.rec Prop (True ∧ True) (fun _ _ => Nat) 5 True h`。`h : (True ∧ True) = True` は `propext` による証明です。
:::

::: proof
パート 1 では、用語の先頭は公理 `Classical.choice` で、すべての引数に適用されます。この定数を先頭に持つリダクション規則はないため、項の各リダクションは引数のリダクションに適用される `Classical.choice` になります。数字のそれぞれの縮約は数字そのものです。公理にはルールが追加されないため、@thm:cic-confluence のパート 1 が引き続き適用され、この用語には数字との共通の縮約がありません。 `Nat` は命題でも構造でもないため、構造の無関連性の証明と η は適用されません。したがって、この用語は定義上は数値と等しくありません。

パート 2 では、`Eq.rec` の ι ステップを `Eq.refl` に縮小するには、大前提 `h` が必要です。 `h` の先頭は `propext` という公理なので、そうではありません。 Lean は、大前提の型のインデックスが等しい場合、つまり `True ∧ True ≡ True` の場合にも ι ステップを受け入れます。これら 2 つの用語は通常のもので、先頭が `And` と `True` と異なるため、定義的には同じではありません。したがって、この用語は固定されており、パート 1 と同様に数字ではありません。
:::

Lean 4.36.0 では、`c0` と `e` という名前の 2 つの項を使用して、`#reduce` は `Classical.choice c0._proof_1` と `tt ▸ 5` を出力します。ここで、`tt` は `propext` による証明です。 `rfl` と `decide` は両方とも `e = 5` で失敗します。この命題は依然として真実であり、`simp [e]` がそれを証明しています。定数ファミリーへのキャストによって値が保持されます。公理は正準性を破りますが、一貫性は破りません。@sec:tstr-set-model は 3 つの公理がすべて成り立つモデルを与えます。 @fig:tstr-canonicity は計算す​​る項と停止する項を示します。

::: figure fig:tstr-canonicity {fig=f7-tstr-canonicity width=1.0}
公理 `choice` を使用した第 9 章のカーネル内の `Nat` 型の 2 つの閉じた項。上、`double 2`は5ラウンドの弱ヘッド通常形で数字$4$に減少します。一番下、`Nat.add (choice Nat p) 1` は、$p$ の証明 `Nonempty.intro Nat 0` とともに 1 つの `Nat.succ` を与え、その引数はその引数に適用される公理 `choice` であり、これを減縮するルールはありません。
:::

## クローズドタームの実行

次のアルゴリズムは、`Nat` 型の閉じた項の数値を読み取るか、公理がそれを停止する場所を見つけます。

::: algorithm alg:tstr-canonical (終了した用語の数字)
入力: 環境とクローズターム $t : \mathrm{Nat}$。出力: $\underline{k}$ と $t \equiv \underline{k}$ の数値、または見つかった $\mathrm{Nat.succ}$ の数と減少しない項。

1. $k := 0$を設定します。
2. $t$を@alg:cic-whnfでウィークヘッドノーマルフォームに置きます。
3. 結果が$\mathrm{Nat.zero}$の場合は$\underline{k}$を出力します。
4. $\mathrm{Nat.succ}\,a$の場合は、$k := k + 1$と$t := a$を設定し、手順2に進みます。
5. それ以外の場合は、$k$ と結果を出力します。その先頭がリカーサーの場合、それをブロックする定数がその大前提の先頭になります。
:::

::: lean alg:tstr-canonical
:::

```go file=examples/F7/tstr/canonical.go region=tstr-canonical
// Canonical evaluates a closed term of type Nat in the kernel k: it puts
// the term in weak head normal form, counts a Nat.succ and goes on with its
// argument, and ends at Nat.zero or at a head that is neither.
func Canonical(k *cic.Kernel, t cic.Term) Result {
    var r Result
    for round := 1; ; round++ {
        var steps []string
        w := k.Whnf(t, &steps)
        name, as := head(w)
        if len(steps) == 0 {
            steps = []string{"no step"}
        }
        shape := cic.Show(w)
        switch {
        case name == "Nat.zero" && len(as) == 0:
            r.Trace = append(r.Trace, fmt.Sprintf("%d  %s  ⇒  Nat.zero", round, strings.Join(steps, ", ")))
            r.Done = true
            return r
        case name == "Nat.succ" && len(as) == 1:
            r.Trace = append(r.Trace, fmt.Sprintf("%d  %s  ⇒  Nat.succ ·", round, strings.Join(steps, ", ")))
            r.N++
            t = as[0]
        default:
            r.Trace = append(r.Trace, fmt.Sprintf("%d  %s  ⇒  %s", round, strings.Join(steps, ", "), shape))
            r.Stuck, r.Blocked = w, blocker(k, w)
            return r
        }
    }
}
```

@thm:tstr-canonicity により、公理のない環境では、ループはステップ 3 で終了します。各ラウンドで 1 つの $\mathrm{Nat.succ}$ が削除され、@thm:cic-sn が各ラウンドのステップを制限します。 `double` を使用した第 9 章の環境は、`Prop` の帰納的 `Nonempty` と公理 `choice : Π(α : Type). Nonempty α → α` によって拡張され、2 つの実行が行われます。コマンド `tstr -canon 'double 2'` が出力する

```text
1  δ double, β, δ Nat.add, β, β, ι Nat.rec, β, β  ⇒  Nat.succ ·
2  ι Nat.rec, β, β  ⇒  Nat.succ ·
3  ι Nat.rec  ⇒  Nat.succ ·
4  no step  ⇒  Nat.succ ·
5  no step  ⇒  Nat.zero
numeral 4
```

`Nat.add (choice Nat (Nonempty.intro Nat 0)) 1` の場合は印刷されます

```text
1  δ Nat.add, β, β, ι Nat.rec, β, β  ⇒  Nat.succ ·
2  ι Nat.rec  ⇒  choice Nat (Nonempty.intro Nat 0)
stuck after 1 succ: choice blocks the reduction
```

`Nonempty` の再帰関数は `Prop` のみに消去されるため、公理のない項は証明 `Nonempty.intro Nat 0` から数値を取り出すことはできません。

::: check chk:tstr-canonicity
1. @thm:tstr-canonicity の証明では、環境には公理が存在しないという証明がどこで使用されていますか?
2. `(λ(x : Nat). 3) (choice Nat (Nonempty.intro Nat 0))` という用語には、公理 `choice` が含まれています。定義的には数値に等しいのでしょうか?
:::
