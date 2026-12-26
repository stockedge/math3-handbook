---
title: 「リカーサー」
---

リカーサーにはコンストラクターごとに 1 つのケースがあり、コンストラクターの引数ごとに 1 つの引数と、再帰引数ごとに 1 つの帰納仮説があります。このセクションでは、レシピを正確にし、そのステップが型を維持していることを証明し、帰納法を命題への再帰子として読み取ります。

::: definition def:indt-recursor (リカーサー)
@def:indt-declaration のような宣言を取得します。動機は家族`motive : T p⃗ → Sort v`。コンストラクター $c : (a_1 : A_1) \to \cdots \to (a_m : A_m) \to T\,\vec{p}$ の場合、その小前提は型です。
$$ M_c = (a_1 : A_1) \to \cdots \to (a_m : A_m) \to H_{l_1} \to \cdots \to H_{l_q} \to \mathrm{motive}\,(c\,\vec{a}), $$
ここで、$l_1 < \cdots < l_q$ は再帰引数であり、$A_l = (\vec{y} : \vec{B}) \to T\,\vec{p}$ と $r \ge 0$ が $\vec{y}$ を結合する場合の $H_l = (\vec{y} : \vec{B}) \to \mathrm{motive}\,(a_l\,\vec{y})$ です。 $T$ の再帰子 (コンストラクター $c_1, \dots, c_n$ の場合) は、次の型の定数です。
$$ T.\mathrm{rec} : \{\vec{p}\} \to \{\mathrm{motive}\} \to M_{c_1} \to \cdots \to M_{c_n} \to (t : T\,\vec{p}) \to \mathrm{motive}\,t. $$
$c_j$ の場合のステップは、$f_1, \dots, f_n$ の場合は $\vec{f}$ です。
$$ T.\mathrm{rec}\,\vec{f}\,(c_j\,\vec{a}) \to f_j\,\vec{a}\,h_{l_1} \cdots h_{l_q}, \qquad h_l = \lambda \vec{y}.\,T.\mathrm{rec}\,\vec{f}\,(a_l\,\vec{y}). $$
:::

::: lean def:indt-recursor
:::

これらのステップは $T$ の ι ルールであり、一緒になってエリミネーターの計算である **ι-リダクション** を構成します。 $r = 0$ の場合、$h_l$ という用語は $T.\mathrm{rec}\,\vec{f}\,a_l$ です。システム T では、$R_A\,a\,g\,n$ は `Nat.rec (motive := fun _ => A) a g n` であり、その @def:indt-system-t の 2 つのステップは、`Nat` の ι ルールです。任意の動機を持つ `Nat` の場合、定義により F4 の @def:typ-recursor が得られ、ι ルールにより @thm:typ-nat-rec の 2 つの方程式が得られます。レシピは@fig:indt-recursorが描きます。

::: figure fig:indt-recursor {fig=f7-indt-recursor width=1.0}
リカーサーのタイプのレシピ。パラメーターは暗黙の引数になり、次に動機と各コンストラクターの 1 つの小前提が続き、最後に大前提 $t$ が続きます。小前提は、そのコンストラクターの引数をコピーし、帰納的な引数ごとに仮説を追加し、コンストラクターの動機で終わります。
:::

`examples/F7/indt` の `Minor` は定義に従い、Leanと同じように仮説に名前を付けます。

```go file=examples/F7/indt/recursor.go region=indt-recursor
// Minor gives the case of the recursor for the constructor c: its arguments,
// a hypothesis for each recursive one, and the motive at c.
func (d *Decl) Minor(c Ctor) *Ty {
    args, res := d.Args(c)
    bs := append([]Binder{}, args...)
    for _, a := range args {
        if !d.Recursive(a) {
            continue
        }
        ys, r := named(a.Ty)
        var yv []*Ty
        for _, y := range ys {
            yv = append(yv, Name(y.Name))
        }
        ih := App("motive", append(d.indices(r), App(a.Name, yv...))...)
        bs = append(bs, Binder{Name: a.Name + "_ih", Ty: Close(ys, ih)})
    }
    goal := App("motive", append(d.indices(res), d.ctorApp(c, args))...)
    return Close(bs, goal)
}
```

バイナリ ツリー上で、`indt -decl Tree` は宣言、判定 `strictly positive` を出力し、その後

```text
Tree.rec : {α : Type} → {motive : Tree α → Sort u} → motive Tree.leaf → ((l : Tree α) → (a : α) → (r : Tree α) → motive l → motive r → motive (Tree.node l a r)) → (t : Tree α) → motive t
  Tree.rec leaf node Tree.leaf ⟶ leaf
  Tree.rec leaf node (Tree.node l a r) ⟶ node l a r (Tree.rec leaf node l) (Tree.rec leaf node r)
```

Leanは、`set_option pp.fieldNotation false` を使用して、`#check @Tree.rec` に対して同じタイプを出力し、`Sort u` に対しては `Sort u_1` を使用します。関数型の再帰引数は、各値の仮説を取得します。プログラムの型 `Ord` には、コンストラクター `zero`、`succ`、および `lim (f : Nat → Ord)` があり、`lim` のケースは `(f : Nat → Ord) → ((a : Nat) → motive (f a)) → motive (Ord.lim f)` です。

::: theorem thm:indt-recursor-type (リカーサーの種類)
@def:indt-declaration のような各宣言について、各 ι ルールは型を保持します。つまり、左側に型がある場合、右側も同じ型 ($\mathrm{motive}\,(c_j\,\vec{a})$) になります。
:::

::: proof
左側の $T.\mathrm{rec}\,\vec{f}\,(c_j\,\vec{a})$ に型を持たせ、パラメーターと動機を指定します。次に、各 $f_i$ は $M_{c_i}$ および $c_j\,\vec{a} : T\,\vec{p}$ 型を持つため、各 $a_l$ は前の引数が置換された $A_l$ 型になります。適用規則により、左側のタイプは $\mathrm{motive}\,(c_j\,\vec{a})$ になります。

右側では、$a_1, \dots, a_m$ に適用される $f_j : M_{c_j}$ のタイプは $H_{l_1} \to \cdots \to H_{l_q} \to \mathrm{motive}\,(c_j\,\vec{a})$ で、指定された $\vec{a}$ が各 $H_l$ に置換されます。仮説は $M_{c_j}$ のすべての引数の後に来るため、これは許可されます。 $h_l : H_l$を表示するまでです。 $A_l = (\vec{y} : \vec{B}) \to T\,\vec{p}$にしましょう。バインダー $\vec{y} : \vec{B}$ では、用語 $a_l\,\vec{y}$ の型は $T\,\vec{p}$ であるため、$T.\mathrm{rec}\,\vec{f}\,(a_l\,\vec{y}) : \mathrm{motive}\,(a_l\,\vec{y})$ となり、$\vec{y}$ を抽象化すると $h_l : H_l$ になります。したがって、右側には$\mathrm{motive}\,(c_j\,\vec{a})$というタイプがあります。
:::

::: lean thm:indt-recursor-type
:::

仮説 $H_l$ は再帰呼び出し $h_l$ のタイプであり、これ以上のステップは必要ないため、動機は任意のファミリーにすることができ、1 つの再帰子が関数と証明に役立ちます。

## 値のステップ

@fig:indt-iota は、リスト `[1, 2]` 上の 1 つの ι ステップを示します。結果内の再帰呼び出しは小さいリストに含まれるため、呼び出しは停止します。

::: figure fig:indt-iota {fig=f7-indt-iota width=1.0}
リストの ι ステップ。 `List.cons 1 [2]` のリカーサーは、先頭、尾部、尾部のリカーサーに `f` を適用した場合になります。オレンジ色のルートの `cons` が消費され、青色の末尾が 2 回表示されます。1 回目は `f` の引数として、もう 1 回目はリカーサーの下に表示されます。
:::

::: proposition prop:indt-iota (One ι-step for each constructor) {lean="none: the iota steps on the syntax of terms are not defined in Lean, where the recursor is a function"}
$T$ のコンストラクターの再帰引数の形式が $T\,\vec{p}$ で、$r = 0$ であるとします。 $v$ をコンストラクターから構築された閉じた項とし、$|v|$ を $v$ 内の $T$ のコンストラクターの出現数とします。 $\vec{f}$ を変数とします。この場合、$T.\mathrm{rec}\,\vec{f}\,v$ からの ι ステップの各シーケンスは有限であり、それぞれの最大シーケンスは $|v|$ ステップを持ち、再帰子のない項で終了します。
:::

::: proof
用語に、その中の $T.\mathrm{rec}\,\vec{f}\,u$ の出現に対する重み $\sum |u|$ を与えます。このような各 $u$ は、$T\,\vec{p}$ 型の $v$ の部分項であるため、コンストラクターで始まります。 $T.\mathrm{rec}\,\vec{f}\,(c\,\vec{a})$ の ι ステップでは、重み $|c\,\vec{a}| = 1 + \sum_l |a_l|$ が削除され、$h_l = T.\mathrm{rec}\,\vec{f}\,a_l$ 呼び出しの重みである $\sum_l |a_l|$ が追加されます。 $c$ の他の引数は $T\,\vec{p}$ 型ではなく、リカーサーを保持しません。したがって、各ステップで重みがちょうど 1 だけ減ります。再帰子を含む項は、$u$ がコンストラクターで始まるため、正の重みと ι-redex を持ちます。最初の項には重み $|v|$ があるため、すべての最大シーケンスには $|v|$ ステップがあり、再帰子なしで重み 0 で終了します。
:::

システム T では、数値 $\underline{n}$ には $n + 1$ コンストラクターがあり、`TestSystemT` は、$R_{\mathbb{N}}\,0\,(\lambda k.\lambda r.S\,(S\,r))\,\underline{n}$ が $n + 1$ ι ステップを取ることをチェックします。

## 誘導

動機が `Prop` に到達すると、コンストラクターのケースは帰納法による証明のケースとなり、リカーサーはすべての値に対するステートメントを証明します。

::: proposition prop:indt-induction (帰納と独自性)
1. 動機 `motive : T p⃗ → Prop` の場合、$T.\mathrm{rec}$ の型は $T$ の構造帰納法の原理です。プロパティが各再帰引数で成立するたびに $c\,\vec{a}$ で成立する場合、それはすべての $t$ で成立します。
2. `motive : T p⃗ → Sort v`、ケース $\vec{f}$、および $g : (t : T\,\vec{p}) \to \mathrm{motive}\,t$ が方程式としての ι ルールを満たすようにします:各 $j$ とすべての $\vec{a}$ について $g\,(c_j\,\vec{a}) = f_j\,\vec{a}\,(\lambda \vec{y}.\,g\,(a_l\,\vec{y}))_l$。次に、関数拡張性を考慮して、すべての $t$ に対して $g\,t = T.\mathrm{rec}\,\vec{f}\,t$ になります。
:::

::: proof
パート 1 は、命題 $\mathrm{motive}\,t$ で読み取られた @def:indt-recursor です。$M_c$ は $c$ の場合であり、$H_l$ は $a_l$ での仮説です。

パート 2 では、動機 `fun t => g t = T.rec f⃗ t` を使用して、パート 1 によって $g\,t = T.\mathrm{rec}\,\vec{f}\,t$ を証明します。 $c_j\,\vec{a}$ では、仮説によりすべての $\vec{y}$ に対して $g\,(a_l\,\vec{y}) = T.\mathrm{rec}\,\vec{f}\,(a_l\,\vec{y})$ が与えられるため、関数拡張性により $\lambda \vec{y}.\,g\,(a_l\,\vec{y}) = h_l$ になりますが、$r = 0$ の場合は必要ありません。それから
$$ g\,(c_j\,\vec{a}) = f_j\,\vec{a}\,(\lambda \vec{y}.\,g\,(a_l\,\vec{y}))_l = f_j\,\vec{a}\,(h_l)_l = T.\mathrm{rec}\,\vec{f}\,(c_j\,\vec{a}), $$
$g$ の方程式と ι ルールによる。
:::

::: lean prop:indt-induction
:::

`Nat` の場合、パート 2 は @thm:typ-nat-rec の独自性です。Leanでは、リストの帰納法による証明は `Prop` を動機とする `List.rec` であり、ι ステップは `rfl` が証明する定義上の等価性です。

```lean
theorem append_nil' {α : Type} (l : List α) : l ++ [] = l :=
  List.rec (motive := fun l => l ++ [] = l) rfl (fun x _ ih => congrArg (x :: ·) ih) l

example {α β : Type} (a : β) (f : α → List α → β → β) (x : α) (xs : List α) :
    List.rec (motive := fun _ => β) a f (x :: xs) = f x xs (List.rec (motive := fun _ => β) a f xs) := rfl
```

`x :: xs` のケースは、`List.append` のステップ後のタイプ `x :: (xs ++ []) = x :: xs` を持ち、`ih : xs ++ [] = xs` から `congrArg` が与えられます。

::: check chk:indt-recursor
1. `Ord.rec` にはいくつの小前提があり、それぞれはどのような仮説を採用しますか?
2. `Nat.rec`のιルールを`Nat.succ n`に書きます。
:::
