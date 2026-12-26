---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:lkern-role
1. カーネル。エラボレータは用語を `addDecl` に渡し、カーネルはその型を推論して指定された型と比較しますが、比較は失敗し、宣言は環境に入りません。
2. すべての宣言はカーネルを通過するため、カーネルのバグにより誤ったステートメントが通過する可能性があります。エラボレータのバグは証明を失敗させるだけです。カーネルが小さいほど、リーダーがチェックして信頼する必要があるコードは少なくなります。
:::

::: answer chk:lkern-expressions
1. `lam a (sort zero) (lam b (sort zero) (bvar 1))`。 `Prop` は `Sort 0` であり、`a` は `bvar 1` です。これは、1 つのバインダー (`b` のバインダー) がそのバインダーとそのバインダーの間にあるためです。
2. それは拒否します。チェックの前に、カーネルは型と値に `mvar` が含まれていないこと、および宣言が環境に入らないことをテストします。
:::

::: answer chk:lkern-checking
1. ステップ 3: `whnf_core` は左側で β ステップを実行し、その後、簡単なテストで両側で同じ用語 `OfNat.ofNat Nat 3 (instOfNatNat 3)` が見つかります。 2 番目はステップ 9 で、構造体の η です。左側は 2 つの射影に適用されるコンストラクター `Prod.mk`、右側は変数 `p` です。
2. ステップ 4 の答えは型にのみ依存します。$h_1$ と $h_2$ が命題である等しい型を持っている場合、証明は、それが何であれ等しいです。証明は長期にわたる可能性があるため、それらを比較しても時間だけがかかります。
:::

::: answer chk:lkern-quotients
1. `Quot.ind` は命題 $P\,q$ の証明を構築します。 1 つの命題の 2 つの証明は、@def:lkern-defeq のステップ 4 によって定義的にすでに等しいため、ルールによってチェックの答えが変更されることはありません。
2. `Quot.sound` は、`congrArg e` が適用される証明である $\mathrm{Quot.sound}\,h$ を構築するために 1 回使用されます。型の比較には関与しません。 `Quot.lift` のルールは証明のリストのステップ 3 です。
:::

::: answer chk:lkern-axioms
1. `propext` ($U\,x = V\,x$ の場合)、および `Quot.sound` (機能拡張による $U = V$ の場合)。 `Classical.choice` はこのステップでは使用されません。
2. $U$ を $V$ に書き換えると、項 $\mathrm{choose}\,h_U$ は $\mathrm{choose}\,h'$ になります。ここで、$h'$ は方程式に沿って運ばれる $h_U$ であり、$h_V$ とは異なる項です。証明には、この要素が $v = \mathrm{choose}\,h_V$ である必要があります。 $h'$ と $h_V$ はどちらも $\exists x,\ V\,x$ であることが証明されるため、無関係性を証明する (@def:lkern-defeq のステップ 4) と、これらが定義上等しいことになり、`rfl` で目標は終了します。
:::

::: answer chk:lkern-print-axioms
1. その型 `(N → N) → N → N` は `N` と名付け、宣言の型はその用途の 1 つです。 `N` は公理であり、公理はゼロ使用の連鎖によってそれ自体に到達します。
2. $D(d)$ は空であるため、公理のない宣言は、カーネルが受け入れ、$d$ を含む環境を形成します。この定理は、公理がまったくないLeanの型理論に当てはまります。
:::

::: answer chk:lkern-trust
1. `native_decide` は証明の項に新しい公理を入れ、`#print axioms` はその項が到達するすべての公理を見つけます。 `debug.skipKernelTC` は用語を何も変更しません。宣言はその値をチェックなしで環境に入り、`#print axioms` はチェックの履歴ではなく用語を読み取ります。
2. パート 4: チェックでは推移的ではない関係が判断されるため、型が一連の変換を必要とする適切に型指定された用語は拒否できます。パート 3 では、これを回避できる決定可能なチェックは存在しないと述べています。
:::

## ソリューション

::: solution exr:lkern-expr-succ
`set_option pp.all true` を使用すると、Lean 4.36.0 は用語を次のように出力します。

```text
fun (x : Nat) =>
  @HAdd.hAdd.{0, 0, 0} Nat Nat Nat (@instHAdd.{0} Nat instAddNat) x
    (@OfNat.ofNat.{0} Nat (nat_lit 1) (instOfNatNat (nat_lit 1)))
```

したがって、ツリーは、ヘッド `const HAdd.hAdd [0, 0, 0]` を持つ 6 つのアプリケーションのスパイン上の `lam x (const Nat [])` になります。引数は `const Nat []` 3 回、インスタンス `app (app (const instHAdd [0]) (const Nat [])) (const instAddNat [])`、変数 `bvar 0`、数値 `app (app (app (const OfNat.ofNat [0]) (const Nat [])) (lit (natVal 1))) (app (const instOfNatNat []) (lit (natVal 1)))` です。ノード `Nat`、`HAdd.hAdd`、`instHAdd`、`instAddNat`、`OfNat.ofNat`、および `instOfNatNat` は `const`、1 つの `bvar` は `x`、2 つの `lit` ノードは生のリテラル 1、出力された `nat_lit 1` です。
:::

::: solution exr:lkern-beta-rfl
1 つ目は @def:lkern-whnf の β ステップ、ステップ 1 で、2 つ目は ζ ステップ、ステップ 2 です。どちらも `whnf_core` に属しているため、@def:lkern-defeq のチェックではステップ 3 でそれらが使用されます。そこで、左側は `OfNat.ofNat Nat 3 (instOfNatNat 3)` (右側と同じ項) に縮小され、クイック テストはそれを受け入れます。
:::

::: solution exr:lkern-print-small
`t1`は`Or.inl hp`です。その定数は、帰納型である `Or` と `Or.inl` とそのコンストラクターであり、その型には公理名がないため、`'t1' does not depend on any axioms` になります。 `t2` は `Classical.em` を使用するため、その 3 つの公理を継承し、他の定数 `Or.elim`、`id`、および `absurd` は何も追加しません: `'t2' depends on axioms: [propext, Classical.choice, Quot.sound]`。 Lean 4.36.0 では、これら 2 行が出力されます。
:::

::: solution exr:lkern-heights
Lean 4.36.0 では、`a` の高さは 2 です。その値 `OfNat.ofNat Nat 1 (instOfNatNat 1)` は、高さ 1 の `instOfNatNat` と、カウントされない `abbrev` である `OfNat.ofNat` を名前付けします。 `b` は高さ 3、`a` と `instAddNat` はどちらも高さ 2、`c` は高さ 4 です。したがって、`c` が最大の高さになります。

`c ≡ b` のチェックでは、手順 1 ～ 4 は答えられません。定数が異なり、`Nat` は命題ではありません。ステップ 5 では、両方のヘッドが通常の定義であり、`c` の方が高さがあるため、カーネルは `c` を `b` に展開します。簡単なテストでは、`b` と `b` が等しいことがわかります。カーネルは `b` を展開することはなく、したがって `a` を展開することもありません。Leanは `example : c = b := rfl` を受け入れます。
:::

::: solution exr:lkern-eta-pair
ソース `p.1` は `Prod.fst p` であり、その値が射影 `proj Prod 0 p` である定義です。 `p ≡ (p.1, p.2)` の場合、ステップ 1 ～ 8 は答えがありません。`p` は変数であり、右側の先頭にはコンストラクター `Prod.mk` があり、どちらの先頭にもδステップは適用されません。ステップ 9 (構造の η) では、`Prod.fst p` と `proj Prod 0 p` および `Prod.snd p` と `proj Prod 1 p` を比較し、それぞれの比較は 1 つのδステップ後に成功します。

2 つの関数について、ステップ 1 の簡単なテストでは 2 つの λ 項を部分ごとに比較します。新しい変数 `q` のドメインは両方とも `Nat × Nat` で、本体は `q` と `(q.1, q.2)` です。これが再び最初のチェックです。したがって、どちらのチェックも構造に η を使用し、2 番目の両側が λ 項であるため、どちらのチェックも関数に η を使用しません。関数のルール η は、変数 `f` を使用する `f ≡ fun x => f x` のように、一方の辺が λ 項ではない場合に必要です。
:::

::: solution exr:lkern-axioms-std
`Nat.add_comm` は 2 番目の引数の再帰によって証明され、補題 `Nat.zero_add` および `Nat.succ_add` も再帰によって証明されます。再帰は `Nat` のリカーサにコンパイルされ、書き換えは `Eq.mpr` および `congrArg` になります。これらの定数はいずれも公理に達しないため、リストは空になります。

`Classical.em` では、`Classical.choice` は `choose` および `choose_spec` を経由して入力され、$u$、$v$ およびそれらのプロパティを定義します。 `propext` は `hpred` に入り、2 つの意味から $U\,x = V\,x$ になります。 `Quot.sound` は `funext` を介して入力され、これらの方程式は $U = V$ (@thm:lkern-funext) に変わります。
:::

::: solution exr:lkern-funext-steps
これらは定義上同等ではありません。このチェックでは、変数 `n` の本体 `0 + n` と `n` が比較されますが、`Nat.add` が 2 番目の引数で再帰されるため、`Nat.add 0 n` はスタックします。Leanは `f = g` のために `rfl` を拒否します。

証明は、$E\,k\,k' := \forall x,\ k\,x = k'\,x$、$e := \lambda q\,x.\,\mathrm{Quot.lift}\,(\lambda k.\,k\,x)\,(\lambda k\,k'\,p.\,p\,x)\,q$、および $h := \mathrm{Nat.zero\_add}$ を伴う @thm:lkern-funext の項であり、タイプ $\forall n,\ 0 + n = n$、つまり β ステップ後の $E\,f\,g$ を持ちます。 $\mathrm{congrArg}\,e\,(\mathrm{Quot.sound}\,h)$ という用語のタイプは $e\,(\mathrm{Quot.mk}\,E\,f) = e\,(\mathrm{Quot.mk}\,E\,g)$ であり、カーネルはそれを $f = g$ と比較します。どちらも先頭が `Eq` であるため、ステップ 7 で引数を比較します。左側では、β ステップにより $e\,(\mathrm{Quot.mk}\,E\,f)$ が λ 項 $\lambda x.\,\mathrm{Quot.lift}\,(\lambda k.\,k\,x)\,(\ldots)\,(\mathrm{Quot.mk}\,E\,f)$ に変わります。ここで、$f$ も λ 項であるため、簡単なテストでは関数の η を使用せずに本体を比較します。 `Quot.lift` の ι ステップは $(\lambda k.\,k\,x)\,f$ を与え、2 つの β ステップは $f$ の本体である $0 + x$ を与えます。右側は$g$、$x$と同様です。 Lean では、ライブラリの `let` が書き出されます。

```lean
theorem funext' {α : Sort u} {β : α → Sort v} {f g : (x : α) → β x}
    (h : ∀ x, f x = g x) : f = g :=
  let eqv (f g : (x : α) → β x) : Prop := ∀ x, f x = g x
  let extfunApp (q : Quot eqv) (x : α) : β x :=
    Quot.lift (fun (f : (x : α) → β x) => f x) (fun _ _ h => h x) q
  congrArg extfunApp (Quot.sound h)

theorem zfun : (fun n : Nat => 0 + n) = (fun n => n) := funext Nat.zero_add
```

`#print axioms` は両方に `[Quot.sound]` を与えます。
:::

::: solution exr:lkern-quot-iota
$F\,(\mathrm{Quot.mk}\,r\,7)$は$\mathrm{Quot.lift}\,(\lambda n.\,n \% 2)\,h\,(\mathrm{Quot.mk}\,r\,7)$です。 @eq:lkern-quot-iota の ι ステップは $(\lambda n.\,n \% 2)\,7$ を与え、β ステップは $7 \% 2$ を与えます。これは `HMod.hMod 7 2` であり、δ ステップで `Nat.mod 7 2` に展開され、@prop:lkern-nat-literals の算術演算によりリテラル 1 が得られます。右側の `1` は同じリテラルに展開されるため、`rfl` は成功します。

変数 `q` の場合、項 $\mathrm{Quot.lift}\,(\lambda n.\,n \% 2)\,h\,q$ は弱頭部正規形です。ι ステップには最後の引数に `Quot.mk` が必要で、`q` は変数です。 @def:lkern-defeq のステップはリテラルの 1 に関連付けられていないため、Leanは `rfl` を拒否します。また、$F\,(\mathrm{Quot.mk}\,r\,8) = 0$ 以降、`Quot.ind` またはその他の方法で、`F q = 1` をすべての `q` に対して証明することもできません。
:::

::: solution exr:lkern-read-export
式 19 から 21 は `s z`、`s (s z)`、`P (s (s z))` であり、式 23 は `P two` です。 24行目はタイプ21、ボディ23のバインダー`h`、名前16のΠ型です。ボディは`bvar 0`を使用していないので、これは矢印`P (s (s z)) → P two`です。行 25 は `fun h : P (s (s z)) => h` で、ボディは `bvar 0` です。最後の行は、名前 15、型 24、値 25 の定理です。これは、`two_eq` です。テーブルは別々であるため、名前 16 と式 16 は別のオブジェクトです。それを確認するために、カーネルは値のタイプ `P (s (s z)) → P (s (s z))` を推測し、それを `P (s (s z)) ≡ P two` が必要な 24 と比較します: δ `two`、δ `twice`、β および β (@sec:lkern-print-axioms のトレース)。
:::

::: solution exr:lkern-native-decide
`theorem nd : (12345 : Nat) * 6789 = 83810205 := by native_decide` の場合、Lean 4.36.0 は `'nd' depends on axioms: [nd._native.native_decide.ax_1_1]` を出力します。公理のタイプは `decide (12345 * 6789 = 83810205) = true` で、`nd` の値は `of_decide_eq_true` で、インスタンス `instDecidableEqNat` と公理に適用されます。公理が 3 つのうちの 1 つではない (@prop:m3l-axioms-check) ため、`checkaxioms` は `nd` を拒否します。このステートメントは真実ですが、その証明はカーネルがチェックしなかったコンパイラの実行に基づいています。間違った記述: `def liar (n : Nat) : Bool := true` と `@[implemented_by liar] def g (n : Nat) : Bool := false` では、`native_decide` は `g 0 = true` を証明し、一方、`rfl` は `g 0 = false` を証明し、この 2 つから `False` が得られます。属性 `implemented_by` によりそれが可能になります。
:::

::: solution exr:lkern-compute-axioms
ファイルを取得してください

```lean
theorem c1 : 2 + 2 = 4 := rfl
theorem c2 (f : Nat → Nat) : (fun x => f x + 0) = f := funext fun _ => rfl
theorem c3 (p : Prop) : p ∨ ¬p := Classical.em p
```

`lean Cmp.lean -o Cmp.olean` でコンパイルし、`LEAN_PATH=. leanexport Cmp -- c1 c2 c3 > cmp.ndjson` でエクスポートすると、160 個の宣言を含む 3,672 行が書き込まれます。次に、`lkern -axioms -only c1,c2,c3 cmp.ndjson` が出力します。

```text
read 3672 lines, 160 declarations
'c1' does not depend on any axioms
'c2' depends on axioms: [Quot.sound]
'c3' depends on axioms: [propext, Classical.choice, Quot.sound]
```

Lean 4.36.0 の `#print axioms` は同じ 3 行を出力します。 `c1` はリテラルの算術演算によってチェックされ、`c2` は `funext` を使用するため `Quot.sound` を使用し、`c3` は `Classical.em` を使用します。 `lkern -check cmp.ndjson`は`stopped: Eq has universe parameters`で一気に止まります。エクスポートでは最初に依存関係がリストされ、`Eq` は @alg:lkern-check のフラグメントの外側にある最初の宣言であり、ユニバース パラメーターや帰納型はありません。
:::

::: solution exr:lkern-diaconescu-lean
この証明では、`Classical.em` の代わりに `Classical.choose` と `Classical.choose_spec` を使用します。

```lean
theorem diaconescu (p : Prop) : p ∨ ¬p := by
  let U : Prop → Prop := fun x => x = True ∨ p
  let V : Prop → Prop := fun x => x = False ∨ p
  have exU : ∃ x, U x := ⟨True, Or.inl rfl⟩
  have exV : ∃ x, V x := ⟨False, Or.inl rfl⟩
  have hu : U (Classical.choose exU) := Classical.choose_spec exU
  have hv : V (Classical.choose exV) := Classical.choose_spec exV
  -- if p holds, U = V, so the two choices are equal
  have same : p → Classical.choose exU = Classical.choose exV := by
    intro hp
    have hUV : U = V := funext fun x =>
      propext ⟨fun _ => Or.inr hp, fun _ => Or.inr hp⟩
    have hch : ∀ (eU : ∃ x, U x) (eV : ∃ x, V x),
        Classical.choose eU = Classical.choose eV := by
      rw [hUV]; intro _ _; rfl
    exact hch exU exV
  rcases hu with hu | hp
  · rcases hv with hv | hp
    · right
      intro hp
      have e := same hp
      rw [hu, hv] at e
      exact e ▸ trivial
    · exact Or.inl hp
  · exact Or.inl hp
```

Lean 4.36.0 はそれを受け入れ、`#print axioms diaconescu` は `[propext, Classical.choice, Quot.sound]` を出力します。 `rw [hUV]` の後の `rfl` は証明無関係です。両側が $\exists x,\ V\,x$ の証明の `choose` です。最後の行は、$\mathrm{True} = \mathrm{False}$ を `False` の証明に変えます。
:::

::: solution exr:lkern-diaconescu-bool
$U\,b := (b = \mathrm{true}) \vee p$ と $V\,b := (b = \mathrm{false}) \vee p$ とします。彼らは左側で `true` と `false` を保持し、選択により $u$ と $v$、$U\,u$ と $V\,v$ が与えられます。 $p$ が成り立つ場合、各 $b$ の $U\,b \leftrightarrow V\,b$、`propext` は $U\,b = V\,b$ を与え、関数拡張性は $U = V$ を与え、@thm:lkern-diaconescu の証明と同様に、無関連性の証明は $u = v$ を与えます。 $U\,u$ または $V\,v$ の右辺が成立する場合、$p$ になります。それ以外の場合は、$u = \mathrm{true}$、$v = \mathrm{false}$、および $u \neq v$、つまり $\neg p$。

ステップ $u \neq v$ のみが変更されます。`true` と `false` は `Bool` の異なるコンストラクターであり、`Bool.noConfusion` は `False` の証明を経由せずに `true = false` を反論します。この証明では依然として `propext` が使用されています。$U\,b$ と $V\,b$ は異なる命題であり、定義的には等しくありません。$U = V$ ではそれらが等しい必要があります。すべての証明がそれを必要とするということは示していません。 Lean 4.36.0 では、このバージョンは `[propext, Classical.choice, Quot.sound]` に依存します。
:::

::: solution exr:lkern-funext-proof
@thm:lkern-funext の証明では、カーネルは β、ι、β ステップによって $e\,(\mathrm{Quot.mk}\,E\,f)$ を $\lambda x.\,f\,x$ に変換し、同じステップで $e\,(\mathrm{Quot.mk}\,E\,g)$ を $\lambda x.\,g\,x$ に変換します。 2 つの λ 項は本体によって比較されるため、関数に η がなければ、項の型は定義上 $(\lambda x.\,f\,x) = (\lambda x.\,g\,x)$ に等しく、項はこの方程式を証明します。

各 $f$ に対して $f = \lambda x.\,f\,x$ が証明可能であると仮定します。次に、上記の項と対称性と推移性により、$f = \lambda x.\,f\,x = \lambda x.\,g\,x = g$ となり、`funext` が成り立ちます。逆に、`funext` とします。 $(\lambda y.\,f\,y)\,x$ は β ステップで $f\,x$ に減少するため、$\lambda x.\,\mathrm{rfl}$ は $\forall x,\ f\,x = (\lambda y.\,f\,y)\,x$ を証明し、`funext` は $f = \lambda x.\,f\,x$ を与えます。
:::

::: solution exr:lkern-axiom-closure-go
$G$ を、`Deps` がリストする @def:lkern-axiom-dependency の使用をエッジとするグラフとします。したがって、$D(d)$ は、$G$ の $d$ から到達可能な公理のセットになります。 Tarjan のメソッドは、コンポーネントがエッジを持つ各コンポーネントの後に来るように、強く接続されたコンポーネントを出力します。コンポーネント $C$ の場合、プログラムは、$C$ からのエッジを持つ各コンポーネント $C'$ の $S(C')$ とともに、$C$ の公理に $S(C)$ を設定します。

$C$ の各 $d$ に対する $S(C) = D(d)$ を出力順に帰納的に示します。 $C$ からのエッジを持つ各 $C'$ は $C$ の前に来るため、そのメンバーの $S(C') = D(d')$ は $d'$ になります。 $d$ からのパスは、$C$ に留まるか、エッジで $C'$ への分岐を離れます。したがって、$d$ から到達可能な公理は、$C$ または一部の $D(d')$ にあり、$S(C)$ にあります。逆に、$C$ のメンバーは互いに到達し、エッジを介して各 $C'$ に到達するため、$S(C)$ の各要素は $d$ から到達可能です。公理はそれ自体のコンポーネント内にあり、それ自体に到達します。プログラムは、各セットを `Cmp`、つまり `Name.lt` (@prop:lkern-print-axioms) でソートし、同じ形式で出力します。
:::

::: solution exr:lkern-eta-structure-proof
$s = S.\mathrm{mk}\,\vec{p}\,(\mathrm{proj}\,S\,0\,t) \dots (\mathrm{proj}\,S\,(n-1)\,t)$ にしましょう。まず$t$の先頭を定義とします。ステップ 5 では、$s$ の先頭はコンストラクターであり、$t$ の先頭は定義であるため、カーネルは $t$ を展開します。 $t_0 = t$ とし、$t_{j+1}$ をδステップ後の $t_j$ とし、先頭が定義ではない `whnf_core` から $t_k$ までとします。 $k - j$ の帰納法によって、チェックが $t_j \equiv s$ を証明することを示します。 $j = k$ の場合、チェックは $t_k$ でステップ 9 に達し、$\mathrm{proj}\,S\,i\,t$ と $\mathrm{proj}\,S\,i\,t_k$ を比較します。これらは同じフィールドの 2 つの投影であり、ステップ 6 では、同じ $k$ δ ステップが結合された $t$ と $t_k$ を比較します。 $j < k$ の場合、$t_j \equiv s$ のチェックは $t_{j+1} \equiv s$ のチェックまで 1 δ ステップかかり、帰納法によって成功します。

ここで、$t$ の弱い頭部正規形を $S.\mathrm{mk}\,\vec{p}\,\vec{a}$ とします。 δ ステップの後、両側は先頭 $S.\mathrm{mk}$ を持ち、ステップ 7 で引数を比較します。パラメータは等しいです。 $s$ のフィールド $i$ は $\mathrm{proj}\,S\,i\,t$ で、同じδステップと @def:lkern-whnf の射影ステップにより $a_i$ に減ります。したがって、引数が等しいため、チェックは成功します。
:::

::: solution exr:lkern-diaconescu1975
どちらのセットも $\{0, 1\}$ のサブセットであり、式 $p$ で分離して作成されます。 $0 \in A$ と $1 \in B$ なので、どちらも空ではなく、選択公理により、$f(A) \in A$ と $f(B) \in B$ を使用した $\{A, B\}$ 上の $f$ が得られます。 $f(A) = 1$なら$1 = 0 \vee p$、つまり$p$。 $f(B) = 0$の場合は同様に$p$となります。それ以外の場合は、$f(A) = 0$ および $f(B) = 1$。 $p$ が成り立つ場合、拡張性により $A = \{0, 1\} = B$ となり、矛盾する $f(A) = f(B)$ になります。つまり$\neg p$。各ケースは $p \vee \neg p$ であり、引数は除外中間を使用しません。各ケースの分割は、$\{0, 1\}$ の 2 つの要素が等しいかどうかに基づいて行われ、これは決定可能です。

セットの拡張性の公理は、`propext` と `funext` の両方の代わりになります。`propext` と `funext` が $U$ と $V$ を等しくするのと同様に、同じ要素を持つ場合、$A$ と $B$ は等しくなります。 $f$ はセットの関数であるため、$f(A)$ は $A$ にのみ依存します。Leanでは、このステップは無関係であることの証明が必要でした。グッドマンとマイヒルは、構成的集合理論 [@goodman1978] のこの証明を行いました。
:::

::: solution exr:lkern-carneiro2019
$\mathrm{id}_\alpha\,(\mathrm{id}_\beta\,e)$ という用語を考えてみましょう。$\mathrm{id}_\tau : \tau \to \tau$ です。このチェックは、$e : \gamma$ および $\gamma \Leftrightarrow \beta$ であるため、タイプ $\beta$ で $\mathrm{id}_\beta\,e$ を受け入れます。次に、$\beta \Leftrightarrow \alpha$ 以降、タイプ $\alpha$ で $\mathrm{id}_\alpha\,(\mathrm{id}_\beta\,e)$ を受け入れます。この項は、δ ステップと β ステップで $\mathrm{id}_\alpha\,e$ まで減少します。この用語の場合、チェックには $\gamma \Leftrightarrow \alpha$ が必要ですが、これは失敗するため、タイプ $\alpha$ およびすべてのタイプで用語が拒否されます。したがって、リダクションでは、カーネルが決定する関係の型は保持されませんが、推移的な定義上の等価性については保持されます。これはカルネイロのセクション 3.1.2 [@carneiro2019] の例であり、@sec:cic-limits はこの種のタイプ $\alpha$、$\beta$、および $\gamma$ を与えます。
:::
