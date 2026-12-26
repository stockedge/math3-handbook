---
title: 「帰納的宣言」
---

第 8 章では宣言をルールとして読みます。カーネルはこれらのルールを環境に追加する前に、計算の一貫性が保たれているかどうかをチェックします。次に、相互宣言とネストされた宣言をプレーンな種類に縮小します。

::: definition def:cic-inductive (宣言の条件)
$\mathcal{E}$ を適切に形成された環境にしましょう。パラメータ $(\vec{p} : \vec{P})$ と型以前の $T$ の宣言
$$ T : (\vec{p} : \vec{P}) \to (\vec{\imath} : \vec{I}) \to \mathrm{Sort}\,\ell, $$
コンストラクター $c_j : (\vec{p} : \vec{P}) \to (a_1 : A_1) \to \cdots \to (a_m : A_m) \to T\,\vec{p}\,\vec{e}$ を使用すると、次の場合に $\mathcal{E}$ で許容されます。

1. $T$ の型は $\mathcal{E}$ の型です。
2. 各 $c_j$ の型は、公理として $T$ が追加された $\mathcal{E}$ の型です。
3. 各コンストラクターとその中の $T$ の出現ごとに、パラメーターが均一になるように、最初の引数として $\vec{p}$ が順番に含まれます。
4. $T$ は、各 $A_i$ (@def:indt-positive) で厳密に正です。
5. $\ell > 0$ の場合、各 $A_i$ は $\mathrm{Sort}\,u_i$ と $u_i \le \ell$ のタイプを持ちます。

次に、@def:indt-recursor のリカーサ $T.\mathrm{rec}$ は、パラメータ、動機、小前提、インデックス、大前提の順序ですべての引数を明示的に受け取ります。その動機は、各レベルの $\mathrm{Sort}\,u$ で終わり、$\ell > 0$ の場合は $u$、$\ell = 0$ の場合は `Prop` で終わります。
:::

::: lean def:cic-inductive
:::

条件 5 はユニバース制約であり、パラメーターには適用されません。`List (α : Type) : Type` は許容されます。 `Type` のソートは `Type 1` であるため、`Big : Type` のコンストラクター `Big.mk : Type → Big` は制約を破ります。 Lean 4.36.0 は `Big` を拒否します。`Big.mk` のパラメーターは、ユニバース レベル 2 で `Type` 型を持ちます。これは、レベル 1 (`Big` のレベル) 以下ではありません。 `Big` の場合、タイプ `Type` は `Type` 内に収まり、第 10 章のパラドックスが続きます。 `Prop` では、暗黙的な並べ替えは何でも保持できるため、制約は必要ありません。代わりに、動機は制限されています。`Prop` の型は、この章のカーネル内の `Prop` にのみ削除されます。 Lean では、`Eq` や `Acc` などのいくつかの命題をあらゆる種類に消去し、第 10 章でどれがどれであるかを示します。

この章のカーネルは、5 つの条件をこの順序でチェックします。 `chapter.go` 内の `Rejected` の 4 つの宣言を拒否します。

```text
rejected: positivity: D.lam, argument 1 of type D → D: D occurs to the left of an arrow, in D
rejected: positivity: Rose.node, argument 1 of type List Rose: Rose occurs inside an argument of List, in List Rose
rejected: Big.mk: the argument A : Type lives in Type 1, above Type
rejected: positivity: V.mk returns V Nat: the parameter α is replaced by Nat
```

2 行目は、Lean が受け入れる宣言を拒否しています。このセクションの残りの部分では、Lean がそれを @def:cic-inductive を満たす宣言にどのように還元するかを示します。

**相互帰納型**は一緒に宣言され、それぞれが他のコンストラクター内で発生する可能性があります。偶数と奇数はこの種のペアです。

```lean
mutual
  inductive Even : Nat → Prop
    | zero : Even 0
    | succ : (n : Nat) → Odd n → Even (n + 1)
  inductive Odd : Nat → Prop
    | succ : (n : Nat) → Even n → Odd (n + 1)
end
```

Lean 4.36.0 では、`Even.rec` に 2 つの動機 (`Even` の場合は `motive_1`、`Odd` の場合は `motive_2`) と、3 つのコンストラクターのそれぞれに 1 つの小さな前提条件が与えられます。 Leanのカーネルは相互宣言をそのままチェックします。次の結果までに何も新しいことは加えられません。

::: proposition prop:cic-mutual (Mutual types as one family) {lean="none: this library has only the example of trees and forests, not the general case"}
$T_1, \dots, T_n$ を相互帰納型とし、それぞれ $\mathrm{Sort}\,\ell$ にパラメータ $\vec{p} : \vec{P}$ を持ち、インデックスを持たないものとします。 $K$ を、$n$ コンストラクター $k_1, \dots, k_n$ と引数なしの `Type` の帰納型とします。以下に $\vec{p}$ を暗黙的に残した $U : (\vec{p} : \vec{P}) \to K \to \mathrm{Sort}\,\ell$ を、各 $T_j$ の各コンストラクター $c$ に対して 1 つのコンストラクター $c'$ を持つファミリーとします。コンストラクター $c'$ は、$c$ の引数を持ち、各 $T_m$ が $U\,k_m$ に置き換えられ、$U\,k_j$ で終わります。次に、$T_j := U\,k_j$ とコンストラクター $c'$ は相互宣言の規則を満たします。コンストラクターには正しい型があり、相互再帰関数とその ι ルールは $U.\mathrm{rec}$ から定義でき、各 ι ルールは変換による方程式になります。
:::

::: proof
コンストラクターの型は、$U$ の定義に従っています。 $j = 1, \dots, n$ の動機 $M_j : T_j \to \mathrm{Sort}\,u$ を考えてみましょう。 $U$ の動機 $M$ を $K.\mathrm{rec}$ でインデックス上の場合分けして定義し、すべてのソートに消去して、$M\,k_j\,t \to_\iota M_j\,t$ を β までとします。動機 $M$ を持つ $c'$ に対する $U.\mathrm{rec}$ の小前提は、動機 $M_1, \dots, M_n$ を持つ $c$ に対する相互再帰の小前提と変換可能です。 $T_j.\mathrm{rec}$ を $\lambda \vec{f}\,t.\,U.\mathrm{rec}\,M\,\vec{f}\,k_j\,t$ とします。 $c'\,\vec{a}$ 上の $U.\mathrm{rec}$ の ι ステップは、$\vec{a}$ と再帰引数 $a_l : U\,k_m$ の仮説 $U.\mathrm{rec}\,M\,\vec{f}\,k_m\,a_l$ に適用される $c$ のケースを与えます。 β までは $T_m.\mathrm{rec}\,\vec{f}\,a_l$ であり、相互再帰子の ι 規則を与えます。
:::

2 つのタイプの場合、インデックスは `Bool` になります。この章のカーネルは、ツリーとフォレストを次のように宣言します。ツリーには `TF Bool.true`、フォレストには `TF Bool.false` を使用します。ツリーのリストは次のとおりです。

```text
inductive TF : Bool → Type | node : (cs : TF Bool.false) → TF Bool.true | nil : TF Bool.false | cons : (t : TF Bool.true) → (f : TF Bool.false) → TF Bool.false
```

そして、Lean の 2 つの動機の代わりに 1 つの動機 $\Pi(a : \mathrm{Bool}).\,\mathrm{TF}\,a \to \mathrm{Type}$ を持つリカーサーを出力します。

::: definition def:cic-nested (入れ子型誘導型)
$F$ を $T$ より前に宣言された帰納型とします。 $T$ の宣言は、$T$ のコンストラクターの引数に $F\,\vec{q}$ を含む型があり、$\vec{q}$ 内のパラメーターに $T$ が出現する場合、**ネストされた帰納型**となります。以下のように $F\,\vec{q}$ を新しい型に置き換える場合、宣言は許容されます。相互宣言は許容されます。
:::

::: lean def:cic-nested
:::

バラの木は最初の例です: `inductive Rose | node : List Rose → Rose`。ここでは、木にはサブツリーのリストがあります。 `List Rose` 内の `Rose` の発生は、@def:indt-positive の意味では厳密には正ではありません。これにより、先頭でのみ $T$ が許可されます。 `List` は厳密に正の場所でのみパラメーターを使用するため、無害です。 Lean は、`List Rose` を `List` のコンストラクターを持つ新しい型 `RoseList` に置き換え、相互のペアをチェックします。 `#check @Rose.rec` の場合、Lean 4.36.0 プリント

```text
@Rose.rec : {motive_1 : Rose → Sort u_1} → {motive_2 : List Rose → Sort u_1} →
  ((a : List Rose) → motive_2 a → motive_1 (Rose.node a)) → motive_2 [] →
  ((head : Rose) → (tail : List Rose) → motive_1 head → motive_2 tail → motive_2 (head :: tail)) →
  (t : Rose) → motive_1 t
```

2 番目の動機と最後の 2 つの重要な前提は、相互のペアから来ており、`RoseList` は `List Rose` に変換されます。 @fig:cic-nested が翻訳を描画します。

::: figure fig:cic-nested {fig=f7-cic-nested width=1.0}
ネストされた型とその相互変換。左は、引数が `List Rose` である 1 つのコンストラクターを持つ `Rose` です。そうです、`Rose` と `RoseList` の相互ペアです。ここで、`RoseList` には、パラメーターが `Rose` に設定された `List` の各コンストラクターのコピーがあります。 `RoseList` と `List Rose` の間のマップは、各コンストラクターを同じ名前を持つコンストラクターに送信します。
:::

::: theorem thm:cic-nested-reduction (Nested types are mutual types) {lean="none: this library has only the example of lists of trees, not the general case"}
$F$ を、1 つのパラメーター $\alpha$ を持ち、インデックスを持たない帰納型とします。この場合、$\alpha$ は厳密に正にのみ発生し、再帰引数の型は $F\,\alpha$ になります。 $T$ をネストし、そのコンストラクターの引数に $F\,T$ を指定します。 $T'$ と $F'$ を、$T$ のコンストラクター内の各 $F\,T$ が $F'$ になる相互ペアとする。 $F$ の各コンストラクターについて、タイプ $F'$ には、$\alpha$ が $T'$ に置き換えられ、$F\,\alpha$ が $F'$ に置き換えられたコンストラクターがあります。次に、すべての $x$ および $y$ に対して、`Eq` に $\psi\,(\varphi\,x) = x$ および $\varphi\,(\psi\,y) = y$ を含むマップ $\varphi : F' \to F\,T'$ および $\psi : F\,T' \to F'$ があります。
:::

::: proof
$T'$ での動機 $T'$ と $F'$ での $F\,T'$ を使用して、相互ペアのリカーサーで $\varphi$ を定義します。各ケースでは、$T'$ の要素をそれ自体に送信し、$F'$ のコンストラクター $d'$ を $F$ のコンストラクター $d$ に送信します。その際、タイプ $F'$ の再帰引数がそのイメージに置き換えられます。パラメータ $T'$ で $F$ の再帰子を使用して $\psi$ を定義します。反対方向に、$d$ は $d'$ に進み、各再帰引数はそのイメージに渡されます。 $F'$ のコンストラクターの各引数は、$F$ の一致する引数の型を持ち、$\alpha$ の場合は $T'$、$F\,\alpha$ の場合は $F'$ であるため、どちらも適切に型指定されています。

$\psi\,(\varphi\,x) = x$ の場合、$F'$ で動機 $\lambda x.\,\psi\,(\varphi\,x) = x$、$T'$ で動機が true になるように、相互ペアのリカーサーを `Prop` に使用します。 $d'\,\vec{a}$ の場合、2 つの ι ステップにより $\psi\,(\varphi\,(d'\,\vec{a})) \equiv d'\,\vec{b}$ が得られます。$a_i$ が再帰引数の場合は $b_i = \psi\,(\varphi\,a_i)$、それ以外の場合は $b_i = a_i$ になります。帰納法仮説により $b_i = a_i$ が得られ、合同により方程式が得られます。 $\varphi\,(\psi\,y) = y$ の証明も同じで、$F$ の再帰関数による $y$ の `Prop` への帰納によって行われます。
:::

Lean のカーネルは、$F'$ の `List Rose` を含む相互ペアとして `Rose` をチェックし、リカーサーの型とその ι ルールを変換して戻します。マップ $\varphi$ および $\psi$ は、変換によって何も失われないことを示しています。

::: check chk:cic-inductives
1. `inductive W (α : Type) : Type 1 | mk : (α → Type) → W α` は許容されますか?どの条件で決まるのでしょうか？
2. `RoseList` にはどのコンストラクターがあり、その型は何ですか?
:::
