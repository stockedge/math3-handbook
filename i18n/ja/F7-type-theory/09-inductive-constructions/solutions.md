---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cic-rules
1. $\mathrm{Prop}$ のタイプは $\mathrm{Sort}\,1$ で、$A : \mathrm{Prop}$ のソートは $\mathrm{Sort}\,0$ であるため、$\Pi A{:}\mathrm{Prop}.\,A$ のソートは $\mathrm{Sort}\,(\mathrm{imax}(1, 0)) = \mathrm{Prop}$ になります。 $\mathrm{Type}$ のタイプは $\mathrm{Sort}\,2$ で、$A : \mathrm{Type}$ のソートは $\mathrm{Sort}\,1$ であるため、$\Pi A{:}\mathrm{Type}.\,A$ のソートは $\mathrm{Sort}\,(\mathrm{imax}(2, 1)) = \mathrm{Type}\,1$ になります。
2. δ ステップは $\mathrm{add}$ を展開し、2 つの β ステップは $\mathrm{Nat.rec}\,(\lambda \_.\,\mathrm{Nat})\,2\,(\lambda (k\,\mathit{ih} : \mathrm{Nat}).\,\mathrm{Nat.succ}\,\mathit{ih})\,0$ を与え、1 つの ι ステップは $2$ を与えます。
:::

::: answer chk:cic-inductives
1. はい。 $W\,\alpha : \mathrm{Type}\,1 = \mathrm{Sort}\,2$、つまり$\ell = 2$。引数の型 $\alpha \to \mathrm{Type}$ には $\mathrm{Sort}\,(\mathrm{imax}(1, 2)) = \mathrm{Sort}\,2$ および $2 \le 2$ のソートがあるため、条件 5 が当てはまります。引数に $W$ が出現しないため、他の条件は成立します。
2. `RoseList.nil : RoseList` および `RoseList.cons : Rose → RoseList → RoseList`。パラメーターが `Rose` に設定され、`List Rose` が `RoseList` に置き換えられた `List` のコンストラクター。
:::

::: answer chk:cic-kernel
1. `δ double, β, δ Nat.add, β, β, ι Nat.rec, β, β, ι Nat.rec, β, β, ι Nat.rec`。 1 つのδステップと 1 つのβステップにより、`Nat.add 2 2` が得られます。 `4` はコンストラクターであるため、カーネルは `Nat.add` を展開し、β、β、ι の 3 ラウンドで、引数の内部比較における最後の ι ステップである $2 = \mathrm{Nat.succ}\,(\mathrm{Nat.succ}\,0)$ を介してリカーサーを取得します。
2. 変換可能な引数は、展開せずに 2 つの辺を変換可能にし、多くの場合、このテストは計算よりもはるかに短くなります。失敗してもカーネルは展開されるため、答えは失われません。
:::

## ソリューション

::: solution exr:cic-which-rule
1. ルール const は $\mathrm{Nat.succ} : \mathrm{Nat} \to \mathrm{Nat}$ と $\mathrm{Nat.zero} : \mathrm{Nat}$ を与え、ルートのルール アプリは $\mathrm{Nat.succ}\,\mathrm{Nat.zero} : \mathrm{Nat}$ を与えます。
2. ルール var は、コンテキスト $x : \mathrm{Nat}$ で $x : \mathrm{Nat}$ を与えます。 λ の 2 番目の前提では、ルール Π が `Nat` の const に 2 回適用され、レベル $\mathrm{imax}(1, 1) = 1$ により、$\mathrm{Nat} \to \mathrm{Nat} : \mathrm{Type}$ が得られます。ルートのルール λ により、$\lambda x{:}\mathrm{Nat}.\,x : \mathrm{Nat} \to \mathrm{Nat}$ が得られます。
3. ルール ソートは $\mathrm{Prop} : \mathrm{Sort}\,1$ を与え、ルール var はコンテキスト $A : \mathrm{Prop}$ で $A : \mathrm{Prop}$ を与えます。ルートのルール Π はレベル $\mathrm{imax}(1, 0) = 0$ を与えるため、タイプは $\mathrm{Prop}$ になります。
:::

::: solution exr:cic-delta-step
δステップは$\mathrm{double} \to_\delta \lambda (n : \mathrm{Nat}).\,\mathrm{Nat.add}\,n\,n$です。次に、$\mathrm{double}\,1$ は δ と β によって $\mathrm{Nat.add}\,1\,1$ に、δ と 2 つの β ステップによって $M = \lambda \_.\,\mathrm{Nat}$ および $S = \lambda (k\,\mathit{ih} : \mathrm{Nat}).\,\mathrm{Nat.succ}\,\mathit{ih}$ の $\mathrm{Nat.rec}\,M\,1\,S\,1$ に、1 つの ι ステップによって $S\,0\,(\mathrm{Nat.rec}\,M\,1\,S\,0)$ に、そして 2 つの β ステップによって
$$ \mathrm{Nat.succ}\,(\mathrm{Nat.rec}\,M\,1\,S\,0), $$
頭部がコンストラクターであるため、弱い頭部正規形。内側にさらに ι ステップを追加すると、$\mathrm{Nat.succ}\,1 = 2$ になります。 `cic -conv 'double 1' -with 2` は、`true` とステップ `δ double, β, δ Nat.add, β, β, ι Nat.rec, β, β, ι Nat.rec` を出力します。テストでは、引数によって $\mathrm{Nat.succ}\,(\ldots)$ と $\mathrm{Nat.succ}\,1$ を比較し、最後のステップで引数を減らします。
:::

::: solution exr:cic-is-nested
1. `List Tm` には `List` のパラメータとして `Tm` があるため、ネストされています。これは許容されます。変換では、`List Tm` がコンストラクター `nil` および `cons : Tm → L → L` を持つ型に置き換えられ、これら 2 つの型は厳密に正です。
2. ネストされていません。これは明白な宣言であり、`T` は `Nat → T` において厳密に正です。
3. `List Nat` には `T` が含まれていないため、ネストされていません。分かりやすい宣言です。
4. `Option T` を使用してネストされます。 `Option` は `some` の引数でのみパラメータを使用するため、これは許容されます。
5. 引数の型に `List T` が含まれるため、@def:cic-nested によってネストされます。これは許容されません。変換後、`mk` には引数 `L → Nat` があり、`L` は矢印の左側にあるため、相互宣言は条件 4 に失敗します。
:::

::: solution exr:cic-universe-check
1. はい。 $\mathrm{Box} : \mathrm{Type}\,1 = \mathrm{Sort}\,2$、引数の型 `Type` のソートは $\mathrm{Sort}\,2$ です。
2. はい。 $P$ は `Prop` 内にあり、条件 5 は適用されません。その場合、`P.rec` は `Prop` のみに動機を持ちます。
3. いいえ、$S : \mathrm{Type} = \mathrm{Sort}\,1$、$\alpha$ の引数の型 `Type` のソートは $\mathrm{Sort}\,2$ です。タイプ $\alpha$ の 2 番目の引数のソートは $\mathrm{Sort}\,1$ ですが、問題はありません。
4. はい。パラメータはチェックされず、引数タイプ $\alpha$ のソートは $\mathrm{Type}\,1 = \mathrm{Sort}\,2 \le 2$ です。
:::

::: solution exr:cic-even-odd
Lean 4.36.0:

```lean
inductive EO : Bool → Nat → Prop
  | zero : EO true 0
  | esucc : (n : Nat) → EO false n → EO true (n + 1)
  | osucc : (n : Nat) → EO true n → EO false (n + 1)

def Ev (n : Nat) : Prop := EO true n
def Od (n : Nat) : Prop := EO false n
example : Ev 2 := EO.esucc 1 (EO.osucc 0 EO.zero)
```

`#check @EO.rec` プリント

```text
@EO.rec : ∀ {motive : (a : Bool) → (a_1 : Nat) → EO a a_1 → Prop},
  motive true 0 EO.zero →
    (∀ (n : Nat) (a : EO false n), motive false n a → motive true (n + 1) ⋯) →
      (∀ (n : Nat) (a : EO true n), motive true n a → motive false (n + 1) ⋯) →
        ∀ {a : Bool} {a_1 : Nat} (t : EO a a_1), motive a a_1 t
```

1 つの動機は、最初にブールインデックスを取得します。 `true` での値は `motive_1` または `Even.rec` であり、`false` での値は `motive_2` です。 @prop:cic-mutual の証明と同様に、ファミリー `EO` のリカーサーの動機は、最初のインデックスの `Bool.rec` によって 2 つから定義されます。
:::

::: solution exr:cic-rose-rec
Lean が印刷する順序でマイナーな前提条件を示します。

```lean
noncomputable def Rose.size : Rose → Nat :=
  @Rose.rec (fun _ => Nat) (fun _ => Nat) (fun _ s => s + 1) 0 (fun _ _ a b => a + b)

example : Rose.size (Rose.node [Rose.node [], Rose.node []]) = 3 := rfl
```

`Rose` のリカーサには $R_1$ を書き込み、`List Rose` のコンパニオンには $R_2$ を書き込みます。続いて$R_1\,(\mathrm{node}\,l) \to_\iota R_2\,l + 1$、$R_2\,[\,] \to_\iota 0$、$R_2\,(h :: t) \to_\iota R_1\,h + R_2\,t$。つまり、$R_1\,(\mathrm{node}\,[\,]) \to 0 + 1 = 1$、そして
$$ R_1\,(\mathrm{node}\,[a, b]) \to R_2\,[a, b] + 1 \to R_1\,a + R_2\,[b] + 1 \to 1 + (1 + 0) + 1 = 3. $$
Lean 4.36.0 は、`rfl` による証明を受け入れます。 Lean のコンパイラーはリカーサーをコンパイルしないため、定義は `noncomputable` です。
:::

::: solution exr:cic-four-reductions
ルール const と app は $\mathrm{Eq.refl}\,(\mathrm{Nat} \to \mathrm{Nat})\,\mathrm{Nat.succ} : \mathrm{Eq}\,(\mathrm{Nat} \to \mathrm{Nat})\,\mathrm{Nat.succ}\,\mathrm{Nat.succ}$ を与えます。変換ルールにより最後の引数が変更されます。 $M$ と $S$ を @exr:cic-delta-step のように記述します。次に:

1. η: $\mathrm{Nat.succ} \equiv \lambda x{:}\mathrm{Nat}.\,\mathrm{Nat.succ}\,x$ なので、変数 $x$ に対して $\mathrm{Nat.succ}\,x \equiv \mathrm{Nat.add}\,x\,1$ を表示するだけで十分です。
2. δ: $\mathrm{Nat.add}\,x\,1 \to_\delta (\lambda (n\,m : \mathrm{Nat}).\,\ldots)\,x\,1$;
3. β、β: 結果は $\mathrm{Nat.rec}\,M\,x\,S\,1$ です。
4. ι:$\mathrm{Nat.rec}\,M\,x\,S\,(\mathrm{Nat.succ}\,0) \to_\iota S\,0\,(\mathrm{Nat.rec}\,M\,x\,S\,0)$;
5. β、β: 結果は $\mathrm{Nat.succ}\,(\mathrm{Nat.rec}\,M\,x\,S\,0)$ です。
6. ι、引数: $\mathrm{Nat.rec}\,M\,x\,S\,0 \to_\iota x$。

全4種類が出現する。 @alg:cic-defeq は、`Nat.succ` に対して λ 項を満たすときに最初に η を使用し、次に `Nat.add` を展開して計算します。カーネルは `η, δ Nat.add, β, β, ι Nat.rec, β, β, ι Nat.rec` を出力します。
:::

::: solution exr:cic-guard-fail
1. それは通ります。パターン `S (S k)` は、`n` 上の `match` と、その側の `match` であり、`k` は 2 番目の再帰引数にバインドされているため、構造的には `n` より小さくなります。
2. これは失敗します。呼び出しの引数 `pred (S k)` は、ブランチにバインドされた変数ではなく、`pred` のアプリケーションです。ただし、$\mathrm{pred}\,(S\,k) \twoheadrightarrow k$、および `f n` は、$n$ 呼び出し後の各入力で値 0 で終了します。 @def:cic-guard のガードは構文のテストであるため、このフィックスポイントを拒否し、`f k` で記述された同じ関数を受け入れます。
3. それは通ります。再帰引数は `{struct n}` による最初のもので、呼び出し `g k (S m)` には `k` があり、`n` 上の `match` のブランチ `S k` にバインドされています。 2 番目の引数は大きくなる可能性があります。
4. これは失敗します。呼び出しの引数は `n` 自体であり、その一部ではありません。固定点は終わらない。
:::

::: solution exr:cic-imax
1. $\mathrm{Type} : \mathrm{Sort}\,2$、$A \to A : \mathrm{Sort}\,(\mathrm{imax}(1, 1)) = \mathrm{Sort}\,1$ なので、並べ替えは $\mathrm{Sort}\,(\mathrm{imax}(2, 1)) = \mathrm{Type}\,1$ です。
2. $\mathrm{Prop} : \mathrm{Sort}\,1$、$P \to P : \mathrm{Sort}\,(\mathrm{imax}(0, 0)) = \mathrm{Prop}$ なので、並べ替えは $\mathrm{Sort}\,(\mathrm{imax}(1, 0)) = \mathrm{Prop}$ です。
3. $\mathrm{Nat} : \mathrm{Sort}\,1$ で、本文は命題なので、ソートは $\mathrm{Sort}\,(\mathrm{imax}(1, 0)) = \mathrm{Prop}$ です。
4. $\mathrm{Nat} : \mathrm{Sort}\,1$ と $\mathrm{Prop} : \mathrm{Sort}\,1$ なので、並べ替えは $\mathrm{Sort}\,1 = \mathrm{Type}$ になります。
5. $\mathrm{Type}\,1 : \mathrm{Sort}\,3$、$\alpha \to \mathrm{Prop} : \mathrm{Sort}\,(\mathrm{imax}(2, 1)) = \mathrm{Sort}\,2$ なので、並べ替えは $\mathrm{Sort}\,3 = \mathrm{Type}\,2$ です。

$\max$ では、項目 2 と 3 が変更され、並べ替え $\mathrm{Sort}\,1 = \mathrm{Type}$ が取得され、`Prop` は暗示的ではなくなりました。項目 1、4、および 5 には 0 より上のレベルの本体があり、$\mathrm{imax}$ と $\max$ が一致します。
:::

::: solution exr:cic-lazy-delta
その値は `Nat.add` を使用するため、`Nat.add` は高さ 1、`double` は高さ 2、`quad` は高さ 3 を持ちます。$\mathrm{quad}\,1 \equiv \mathrm{double}\,(\mathrm{double}\,1)$ ではヘッドの定義が異なり、`quad` の方が高くなります。カーネルはそれを展開して 1 つの β ステップを実行し、その後 2 つの辺が等しくなります。手順は`δ quad, β`です。 $\mathrm{double}\,(\mathrm{double}\,1) \equiv \mathrm{Nat.add}\,(\mathrm{double}\,1)\,(\mathrm{double}\,1)$ では、カーネルは高さ 2 の左側の先頭で `double` を展開し、β ステップを 1 つ実行して、右側: `δ double, β` を生成します。この章のカーネルは、`quad` を追加して、次の手順を出力します。

$\mathrm{quad}\,1 \equiv 4$ では、右側はコンストラクターであるため、カーネルは左側を計算する必要があり、1 つの定義を比較する 2 つのアプリケーションはありません。
:::

::: solution exr:cic-compute
この章のコンストラクターを使用して、Lean で `Vec` および `TF` を宣言します。 Lean 4.36.0 は、次の点までの `cic -env` のリカーサーを出力します。

1. Leanにはユニバース変数 `Nat.rec.{u}` があり、動機は `Sort u` になります。ここで、章のカーネルは 1 つのレベル、`Nat.rec.{1}` を動機は `Type` に出力します。Leanでは `List` が `α : Type u` を取得します。
2. Lean はパラメーター、動機、インデックスを暗黙的に作成し、コンストラクターにちなんで各小前提に `(zero : motive Nat.zero)` という名前を付けます。
3. Leanは `Nat.zero` と `n.succ` を出力しますが、カーネルは `0` と `Nat.succ n` を出力し、`List.nil α` の場合は `[]` を出力します。
4. Leanの `Eq.rec.{u, u_1}` は `α : Sort u_1` を取り込み、その動機は `Sort u` に到達します。`Eq` はあらゆる種類に消去され、`#print` は K のようなリダクションをサポートすると述べています。この章のカーネルは、`Eq.rec` に `Prop` への動機のみを与えます。

拒否された宣言のうち、Leanは、`D.lam` に非正の出現があるというメッセージを含む `D`、@sec:cic-inductives のユニバース メッセージを含む `Big`、およびパラメーター `α` が固定されていないため `V` を拒否します。 @thm:cic-nested-reduction の変換により、`Rose` を受け入れます。
:::

::: solution exr:cic-lean
`#print Nat.rec` は、ルール `Nat.rec zero succ Nat.zero ==> zero` および `Nat.rec zero succ n.succ ==> succ n (Nat.rec zero succ n)` を使用して、`recursor Nat.rec.{u} {motive : Nat → Sort u} (zero : motive Nat.zero) (succ : (n : Nat) → motive n → motive n.succ) (t : Nat) : motive t` を与えます。 `#check @Nat.add` は `Nat.add : Nat → Nat → Nat` を与えます。

```lean
example (n : Nat) : Nat.add n 0 = n := rfl

theorem zero_add2 (n : Nat) : Nat.add 0 n = n :=
  Nat.rec (motive := fun m => Nat.add 0 m = m) rfl (fun _ ih => congrArg Nat.succ ih) n
```

`Nat.add` は 2 番目の引数で再帰します。 `0` があると、リカーサーはコンストラクターと出会って計算するため、両側が `n` に減ります。変数 `n` があると、@prop:cic-nat-add のようにリカーサーがスタックし、両側が異なる正規形になります。 `Nat.add 0 (Nat.succ k)` が `Nat.succ (Nat.add 0 k)` になるため、`Nat.succ k` のケースが当てはまります。
:::

::: solution exr:cic-vec-iota
タイプ $\Pi (a : \mathrm{Nat}).\,\mathrm{Vec}\,\alpha\,a \to \mathrm{Type}$、$z : M\,0\,(\mathrm{Vec.nil}\,\alpha)$ の動機に $M$ と書き込みます。
$$ s : \Pi (a : \alpha).\,\Pi (n : \mathrm{Nat}).\,\Pi (v : \mathrm{Vec}\,\alpha\,n).\,M\,n\,v \to M\,(\mathrm{Nat.succ}\,n)\,(\mathrm{Vec.cons}\,\alpha\,a\,n\,v). $$
$i : \mathrm{Nat}$ をインデックス引数とし、$\mathrm{Vec.cons}\,\alpha\,a\,n\,v : \mathrm{Vec}\,\alpha\,i$ とします。生成は $\mathrm{Vec}\,\alpha\,(\mathrm{Nat.succ}\,n) \equiv \mathrm{Vec}\,\alpha\,i$ なので、@thm:cic-confluence のパート 1 により $i \equiv \mathrm{Nat.succ}\,n$ になります。左側の$\mathrm{Vec.rec}\,\alpha\,M\,z\,s\,i\,(\mathrm{Vec.cons}\,\alpha\,a\,n\,v)$は$M\,i\,(\mathrm{Vec.cons}\,\alpha\,a\,n\,v)$というタイプになります。 ι ステップにより次のことが得られます。
$$ s\,a\,n\,v\,(\mathrm{Vec.rec}\,\alpha\,M\,z\,s\,n\,v). $$
ここで $\mathrm{Vec.rec}\,\alpha\,M\,z\,s\,n\,v : M\,n\,v$ は、$s$ の 4 番目の引数の型であるため、右側の型は $M\,(\mathrm{Nat.succ}\,n)\,(\mathrm{Vec.cons}\,\alpha\,a\,n\,v)$ になります。 $i \equiv \mathrm{Nat.succ}\,n$以降は合同なので左辺の型と変換可能です。
:::

::: solution exr:cic-defeq-ends
$\succ^+$ を $\succ$ の推移閉包とし、$a \succ^+ a'$ または $a = a'$、および $b \succ^+ b'$ または $b = b'$ でペアが異なる場合、ペアを $(a, b) > (a', b')$ で順序付けします。 $a$ と $b$ は強く正規化されているため、それらのリダクトとパーツも強く正規化されており、$(a, b)$ からの下降チェーンは $a$ または $b$ からの下降チェーンを与えるため、有限です。 $(a, b)$ 上の @alg:cic-defeq の各呼び出しが、それぞれ小さいペアで有限個の呼び出しとループを行うことを示し、この順序での帰納法によって呼び出しが終了することが証明されます。

強力な正規化項から $\to$ のステップが必要となるため、ステップ 2 は終了します。展開されるステップ 3 の各パスは、$a$ または $b$、またはその両方を、$\to$ の 1 つ以上のステップで到達する小さい方の項で置き換えます。ヘッドが同じ定義である場合、引数のテストでは、小さくて有限数ある $a$ と $b$ の適切な部分のペアに対してアルゴリズムを呼び出します。ステップ 4 では、弱い頭部正規形 $a^*$ および $b^*$ の一部と、$a \twoheadrightarrow a^*$ および $b \twoheadrightarrow b^*$ を比較します。 $a^*$ の一部は、$a \twoheadrightarrow a^*$ 以降に 1 つの適切な部分が続くため、$a$ よりも小さくなります。 λ 項と Π 型の本体は、バインドされた変数の名前変更後に比較され、強力な正規化と順序が維持されます。 η がない場合、他の呼び出しは発生しません。
:::

::: solution exr:cic-nested-twice
相互宣言は、
```text
T'  | node' : L2 → T'
L1  | nil1 : L1 | cons1 : T' → L1 → L1
L2  | nil2 : L2 | cons2 : L1 → L2 → L2
```
そして 3 つのタイプは相互に発生するため、1 つの相互ブロックを形成します。相互再帰子を使用して $\varphi_1$ と $\varphi_2$ を定義し、`List.rec` を使用して逆を定義します。
$$ \varphi_1\,\mathrm{nil1} = [\,], \quad \varphi_1\,(\mathrm{cons1}\,t\,l) = t :: \varphi_1\,l, \qquad \varphi_2\,\mathrm{nil2} = [\,], \quad \varphi_2\,(\mathrm{cons2}\,l\,r) = \varphi_1\,l :: \varphi_2\,r, $$
$$ \psi_1\,[\,] = \mathrm{nil1}, \quad \psi_1\,(t :: l) = \mathrm{cons1}\,t\,(\psi_1\,l), \qquad \psi_2\,[\,] = \mathrm{nil2}, \quad \psi_2\,(l :: r) = \mathrm{cons2}\,(\psi_1\,l)\,(\psi_2\,r). $$
$\psi_2\,(\varphi_2\,x) = x$ の場合、`L1` での動機 $\lambda l.\,\psi_1\,(\varphi_1\,l) = l$、`L2` での $\lambda r.\,\psi_2\,(\varphi_2\,r) = r$、および `T'` での真の命題を持つ `Prop` への相互リカーサーを使用します。 `nil1` と `nil2` の場合は変換により成立します。 `cons1 t l` の場合、ι ステップは $\psi_1\,(\varphi_1\,(\mathrm{cons1}\,t\,l)) \equiv \mathrm{cons1}\,t\,(\psi_1\,(\varphi_1\,l))$ を与え、$l$ での仮説は $\mathrm{cons1}\,t\,l$ を与えます。 `cons2 l r`、$\psi_2\,(\varphi_2\,(\mathrm{cons2}\,l\,r)) \equiv \mathrm{cons2}\,(\psi_1\,(\varphi_1\,l))\,(\psi_2\,(\varphi_2\,r))$、および $l$ および $r$ での仮説の場合、$\mathrm{cons2}\,l\,r$ が得られます。 `L2` の方程式には `L1` の方程式が必要です。これが、2 つのレベルのネストが一緒に証明される理由です。すると、`node : List (List T') → T'`は$\psi_2$の次は`node'`になります。
:::

::: solution exr:cic-kernel-complete
`Nat` および $\to$ から構築された型を単純と呼びます。単純型には Redex がなく、`Nat` 以外の定数もありません。したがって、@thm:cic-confluence のパート 1 では、2 つの単純な型が等しい場合に正確に変換可能であり、@alg:cic-defeq のステップ 1 ではそれらについて「はい」と答えます。 $\Gamma$ がその変数に単純な型を与えられるようにします。

$t$ の帰納法により、$t$ が $\Gamma$ の型を持つ場合、カーネルは $\mathcal{E}; \Gamma \vdash t : A'$ を持つ単純な型 $A'$ を返すことを示します。変数は $\Gamma$ でその型を取得し、`Nat.zero` は `Nat` を取得し、`Nat.succ` は $\mathrm{Nat} \to \mathrm{Nat}$ を取得します。 $\lambda x{:}A_0.b$ の場合、カーネルは const と Π によって $A_0$ の種類を見つけ、帰納法仮説によって $b$ の単純型 $B$ を見つけ、$B$ には変数がないため、$A_0 \to B$ である $\Pi x{:}A_0.B$ を返します。 $f\,a$ の場合、帰納法仮説により、単純型 $T_f$ の $f$ および $A_2$ の $a$ が得られます。生成は$a : A_1$と$f$のΠ型$\Pi x{:}A_1.B_1$になります。 @prop:cic-unique-type、$T_f \equiv \Pi x{:}A_1.B_1$により、$T_f$は矢印$A_3 \to B_3$となり、Π単射により$A_3 \equiv A_1$となります。次に、$A_2 \equiv A_1 \equiv A_3$、つまり $A_2 = A_3$ となり、ステップ 5 のテストの結果は、@alg:cic-defeq のステップ 1 で「はい」となります。カーネルは $B_3$ を返します。各呼び出しは適切な部分にあるため、カーネルは終了します。最後に、$\mathcal{E}; \Gamma \vdash t : A$ と $A$ が単純な場合、$A \equiv A'$ と @prop:cic-unique-type、つまり $A = A'$ となり、最終テストのステップ 1 で「はい」と答えます。

$\mathrm{Nat.rec}.\{1\}$ の場合、生成される型には $(\lambda \_.\,\mathrm{Nat})\,n$ などの用語に適用される動機が含まれるため、それらは正常ではなくなり、変換テストで計算する必要があります。次に証明には、@alg:cic-whnf と @alg:cic-defeq がこれらの型で終了する必要があります。これは、動機が一定の場合のシステム T (@thm:indt-system-t-sn) の正規化から得られます。
:::

::: solution exr:cic-coquand1990
(1) $0 = \lambda X\,z\,s.\,z$ と $S = \lambda n\,X\,z\,s.\,s\,(n\,X\,z\,s)$ とします。 $*$ でコーディングされたペア $A \times A$ を使用して、$\langle 0, 0 \rangle$ から $\lambda \langle x, y \rangle.\,\langle y, S\,y \rangle$ を繰り返し、最初の部分 $\mathrm{pred}\,n = \pi_1\,(n\,(N \times N)\,\langle 0, 0 \rangle\,(\lambda p.\,\langle \pi_2\,p, S\,(\pi_2\,p) \rangle))$ を取得します。数字 $n$ では、ステップ関数が $n$ 回適用され、左端のリダクションがこれらの $n$ のリデックスのそれぞれを縮小するため、少なくとも $n$ の β ステップが必要になります。 `Nat.rec`、$\mathrm{pred} = \mathrm{Nat.rec}\,(\lambda \_.\,\mathrm{Nat})\,0\,(\lambda k\,\_.\,k)$、および $\mathrm{pred}\,(\mathrm{Nat.succ}\,k)$ では、$k$ が何であっても、1 つの ι ステップと 2 つの β ステップが必要です。

(2) $P = \mathrm{Nat.rec}.\{1\}\,(\lambda \_.\,\mathrm{Prop})\,\mathrm{True}\,(\lambda \_\,\_.\,\mathrm{False})$ とすると、$P\,0 \equiv \mathrm{True}$ と $P\,1 \equiv \mathrm{False}$ が ι ステップになります。 $h : \mathrm{Eq}\,\mathrm{Nat}\,0\,1$ から、$\lambda m\,\_.\,P\,m$ を動機とする `Eq.rec` は、`True` の証明を $P\,1 \equiv \mathrm{False}$ の証明に送信します。 Lean 4.36.0:

```lean
theorem zero_ne_one2 : (0 : Nat) = 1 → False := fun h =>
  @Eq.rec Nat 0 (fun m _ => Nat.rec (motive := fun _ => Prop) True (fun _ _ => False) m) True.intro 1 h
```

$P$ の動機 $\lambda \_.\,\mathrm{Prop}$ は `Type` に着地します。これが大規模消去です。

(3) $*$ をセット $\{\emptyset, \{\emptyset\}\}$ として解釈し、タイプ $A : *$ をこれら 2 つのセットのいずれかとして解釈します。 $*$ 内のタイプ $A$ である各項を、$\emptyset$、$\{\emptyset\}$ の 1 つの要素、$\square$、および $\square$ のタイプとして通常の方法でセットのセットとして解釈します。次に、$B : *$ を持つ $\Pi x{:}A.B$ は、$B$ がすべての $x$ について $\{\emptyset\}$ である場合は $\{\emptyset\}$、それ以外の場合は $\emptyset$ になります。このモデルのルールは健全であり、証明に情報が含まれないこの種のモデルは、構築の計算の一貫性を証明します。ここでは $N : *$ が居住しているため、$0$ と $1$ は両方とも $\emptyset$ であり、$\mathrm{Eq}\,N\,0\,1 = \Pi P{:}N \to *.\,P\,0 \to P\,1$ は $\{\emptyset\}$ です。したがって、$\neg(\mathrm{Eq}\,N\,0\,1)$ は空集合であり、この型を持つ閉じた項はありません。誘導性 `Nat` は $*$ の外側の `Type` 内に存在し、その大幅な削除によりモデルが壊れます。
:::

::: solution exr:cic-werner1994
(1) $\mathrm{El} = \mathrm{U.rec}\,(\lambda \_.\,\mathrm{Prop})\,(\lambda A.\,A)$ とします。動機 $\lambda \_.\,\mathrm{Prop}$ はタイプ $U \to \mathrm{Type}$ を持ち、ι ルールは $\mathrm{El}\,(\mathrm{mk}\,A) \to_\iota (\lambda A.\,A)\,A \to_\beta A$ を与えます。

(2) 項 $\mathrm{mk}\,\mathrm{True}$ と $\mathrm{mk}\,\mathrm{False}$ は命題 `U` の証明であるため、定義および合同により等しいです。
$$ \mathrm{True} \equiv \mathrm{El}\,(\mathrm{mk}\,\mathrm{True}) \equiv \mathrm{El}\,(\mathrm{mk}\,\mathrm{False}) \equiv \mathrm{False}. $$
変換ルールは $\mathrm{True.intro} : \mathrm{False}$ を与えます。

(3) コンストラクター `mk` は、$\square$ の型である、作図法のソート $*$ である型 `Prop` の引数を受け取ります。したがって、`U` は小さくなく、@thm:cic-sn は $\square$ への再帰関数を与えません。 Lean 4.36.0 では、`U.rec` に動機 `U → Prop` が与えられます。命題は、コンストラクターが最大 1 つしかなく、そのコンストラクターの各引数が証明であるか、結果のインデックスに出現する場合にのみ、あらゆる種類に消去されます。引数 `A : Prop` はそのどちらでもありません。
:::
