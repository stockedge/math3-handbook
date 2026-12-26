---
title: 演習
---

::: exercise exr:lkern-expr-succ {level=1}
`fun x : Nat => x + 1` のカーネル式を、開発者が明示した引数 (@sec:lkern-expressions) を使用して、@def:lkern-expression のコンストラクターのツリーとして記述します。どのノードが `const`、どれが `bvar`、どれが `lit` ですか? `set_option pp.all true` と `#check` でツリーを確認してください。
:::

::: exercise exr:lkern-beta-rfl {level=1}
@def:lkern-whnf のどのステップが `(fun x => x) 3 ≡ 3` を作り、どのステップが `(let y := 3; y) ≡ 3` を作りますか?カーネルは @def:lkern-defeq のどのステップでそれを使用しますか?
:::

::: exercise exr:lkern-print-small {level=1}
Lean を使用しない場合、`#print axioms` が `theorem t1 (p q : Prop) (hp : p) : p ∨ q := Or.inl hp` と `theorem t2 (p : Prop) (h : ¬¬p) : p := (Classical.em p).elim id (fun hn => absurd hn h)` に対して何を出力するかを予測します。次に、Leanをチェックインします。
:::

::: exercise exr:lkern-heights {level=1}
`def a : Nat := 1`、`def b : Nat := a + a`、`def c : Nat := b` を考えてみましょう。三人のうち一番身長が高いのはどれですか? `c ≡ b` のチェックでは、カーネルはどの定義を最初に展開しますか、また `a` を展開することはありますか?
:::

::: exercise exr:lkern-eta-pair {level=2}
`p : Nat × Nat` については、`p ≡ (p.1, p.2)` を証明する @def:lkern-defeq の手順と、`(fun q : Nat × Nat => q) ≡ (fun q => (q.1, q.2))` を証明する手順をリストします。どのステップで関数に η が必要で、どの η が構造に必要ですか?
:::

::: exercise exr:lkern-axioms-std {level=2}
`#print axioms Nat.add_comm` は公理に依存しないことを出力し、`#print axioms Classical.em` は 3 つの公理に依存することを出力します。証明から両方の答えを説明します。`Nat.add_comm` はどのように証明され、各公理は `Classical.em` に入るのか?
:::

::: exercise exr:lkern-funext-steps {level=2}
`f := fun n : Nat => 0 + n`と`g := fun n : Nat => n`、そして`h : ∀ n, f n = g n`を証明`Nat.zero_add`とする。 `f` と `g` は定義上同じですか? `funext h` という用語を @thm:lkern-funext のように書き、カーネルがそのタイプが `f = g` であることを確認する手順をリストします。
:::

::: exercise exr:lkern-quot-iota {level=2}
`Nat`、および `F := Quot.lift (fun n => n % 2) (fun x y h => h)` に `r x y := x % 2 = y % 2` を設定します。 `F (Quot.mk r 7)` を段階的に減らします。Leanが変数 `q : Quot r` に対して、`rfl` による `F (Quot.mk r 7) = 1` を受け入れるのに、`rfl` による `F q = 1` を拒否するのはなぜですか?
:::

::: exercise exr:lkern-read-export {level=2}
以下の行は、`Tiny.lean` (@sec:lkern-print-axioms) のエクスポートの一部であり、式 4、5、10、16、および 22 は、`P`、`z`、`bvar 0`、`s`、および `two` です。定理の型と値をツリーとして再構築し、名前を付けます。

```text
{"app":{"arg":5,"fn":16},"ie":19}
{"app":{"arg":19,"fn":16},"ie":20}
{"app":{"arg":20,"fn":4},"ie":21}
{"app":{"arg":22,"fn":4},"ie":23}
{"forallE":{"binderInfo":"default","body":23,"name":16,"type":21},"ie":24}
{"ie":25,"lam":{"binderInfo":"default","body":10,"name":16,"type":21}}
{"thm":{"all":[15],"levelParams":[],"name":15,"type":24,"value":25}}
```
:::

::: exercise exr:lkern-native-decide {level=2}
定理 `nd` は `native_decide` によって証明されます。 Lean 4.36.0 では `#print axioms nd` は何を出力しますか?また、公理のタイプは何ですか?この記述は正しいのに、math3-lean の `checkaxioms` が `nd` (@prop:m3l-axioms-check) を拒否するのはなぜですか? `native_decide` が証明し、それが偽であるというステートメントを与え、どの属性がそれを可能にするかを述べてください。
:::

::: exercise exr:lkern-compute-axioms {level=2 compute=true}
3 つの定理を含むLean ファイルを作成します。1 つは `rfl` で証明され、1 つは `funext` で証明され、もう 1 つは `Classical.em` で証明されます。 `leanexport` と 3 つの定理の名前を使用してエクスポートし、エクスポートで `lkern -axioms` を実行し、各行を Lean の `#print axioms` と比較します。次に、`lkern -check` を実行して、停止する場所とその理由を伝えます。
:::

::: exercise exr:lkern-diaconescu-lean {level=2 lean=true}
@thm:lkern-diaconescu の証明を `Classical.em` ではなく、`Classical.choose` と `Classical.choose_spec` で Lean に書き、それが `propext`、`Classical.choice`、`Quot.sound` に依存していることを `#print axioms` で確認します。
:::

::: lean exr:lkern-diaconescu-lean
:::

::: exercise exr:lkern-diaconescu-bool {level=3}
`Prop` の代わりに `Bool` で述語 $U\,b := (b = \mathrm{true}) \vee p$ および $V\,b := (b = \mathrm{false}) \vee p$ を使用して @thm:lkern-diaconescu を証明します。どのステップが変わりますか? `propext`はまだ必要ですか?
:::

::: exercise exr:lkern-funext-proof {level=3}
関数に η を使用しないカーネルで @thm:lkern-funext を証明します (@def:lkern-defeq のステップ 8 はありません)。同じ項が $(\lambda x.\,f\,x) = (\lambda x.\,g\,x)$ を証明することを示します。このようなカーネルでは、$f = \lambda x.\,f\,x$ がすべての $f$ に対して証明できる場合に限り、すべての $f$ および $g$ に対して `funext` が続くことを示します。
:::

::: exercise exr:lkern-axiom-closure-go {level=3}
@alg:lkern-axioms がエクスポートの各宣言 $d$ に @def:lkern-axiom-dependency のセット $D(d)$ を与えることを証明します。 Tarjan のメソッドは、エッジのあるコンポーネントの後に、強く接続された各コンポーネントを終了することを使用します。
:::

::: exercise exr:lkern-eta-structure-proof {level=3}
@prop:lkern-eta-structure の証明は、$t$ のままステップ 9 まで到達したものとします。 $t$ のチェックにかかる δ ステップの数に関する帰納法によって、頭部が定義である項 $t$ の命題を証明します。弱い頭部正規形がコンストラクター アプリケーション $S.\mathrm{mk}\,\vec{p}\,\vec{a}$ である $t$ についても証明します。
:::

::: exercise exr:lkern-diaconescu1975 {level=4 source=diaconescu1975}
ディアコネスクは選択公理が成り立つトポスがブールであることを証明した。彼の議論を集合論で書きます。ステートメント $p$ に対して、$A = \{x \in \{0, 1\} \mid x = 0 \vee p\}$ と $B = \{x \in \{0, 1\} \mid x = 1 \vee p\}$ とし、$\{A, B\}$ で選択関数を取ります。 $p \vee \neg p$ を証明し、集合論のどの公理が `propext` と `funext` の代わりになるかを答えてください。
:::

::: exercise exr:lkern-carneiro2019 {level=4 source=carneiro2019}
Carneiro は、定義上の等価性の代わりに変換規則で使用されるカーネルのチェックでは、主語の削減が失われることを示しています。 $\alpha$、$\beta$、および $\gamma$ を、チェックに $\alpha \Leftrightarrow \beta$ と $\beta \Leftrightarrow \gamma$ があるが、@sec:cic-limits のように $\alpha \Leftrightarrow \gamma$ ではないタイプであるとし、$e : \gamma$ とします。 $\mathrm{id}_\alpha$ および $\mathrm{id}_\beta$ を使用して、タイプ $\alpha$ でチェックが受け入れ、タイプ $\alpha$ で拒否される用語に縮小する用語を作成します。
:::
