---
title: 純粋な λ 項
---

このセクションでは、用語を定義し、それらをツリーとして描画し、自由変数と束縛変数を定義します。これは、バインドされた変数の名前のみが異なる 2 つの項を等しいものとして扱う規則で終わります。

## 用語とツリー

::: definition def:ulc-term (純粋なλ項)
無限の変数セット $x, y, z, x', y', \dots$ を修正します。 **純粋な λ 項**は次の規則によって定義されます。

1. 各変数 $x$ は純粋な λ 項です。
2. $M$ と $N$ が純粋な λ 項の場合、アプリケーション $(M N)$ は 1 つです。
3. $x$ が変数で、$M$ が純粋な λ 項の場合、抽象化 $(\lambda x.M)$ は 1 です。

他に純粋な λ 項はありません。この章では、「項」は純粋な λ 項を意味します。
:::

::: lean def:ulc-term
:::

括弧は 3 つの規則により省略されます。外側のブラケットは削除されます。アプリケーションは左側にグループ化されるため、$M N P$ は $((M N) P)$ になります。 $\lambda$ の本体は可能な限り右に移動するため、$\lambda x.M N$ は $(\lambda x.M) N$ ではなく $\lambda x.(M N)$ になります。 $\lambda x.\lambda y.M$ の場合は $\lambda x y.M$ とも書きます。たとえば、$\lambda x.x(\lambda y.yx)z$ は $(\lambda x.((x (\lambda y.(y x))) z))$ です。

用語はツリーです。変数は葉です。アプリケーションは、左側に関数、右側に引数という 2 つの子を持つノードです。抽象化 $\lambda x.M$ は、本体 $M$ という 1 つの子を持つノードです。 @fig:ulc-tree は $\lambda x.x(\lambda y.yx)z$ のツリーを描画します。用語はルールによって構築されるため、これらのルールに基づく帰納法によってすべての用語についての事柄を証明し、用語の再帰によって用語の関数を定義します ([[recursive-definition|recursive Definitions]])。用語のサイズは、そのツリーのノードの数です。変数のサイズは $1$ で、項 $M N$ のサイズは $1$ に $M$ および $N$ のサイズを加えたもので、$\lambda x.M$ のサイズは $1$ に $M$ のサイズを加えたものです。 @fig:ulc-tree の用語のサイズは $9$ です。

::: figure fig:ulc-tree {fig=f7-ulc-tree width=0.8}
$\lambda x.x(\lambda y.yx)z$のツリー。アプリケーション ノード @ には、左側に関数、右側に引数があります。破線の円弧は、バインドされた変数の各オカレンスを、それをバインドする $\lambda$、その上にある同じ名前の最も近い $\lambda$ に結合します。 2 番目の色の変数 $z$ は無料です。
:::

## 自由変数と束縛変数

用語内の $x$ の出現は、ツリー内でその上の $\lambda x$ の本体内にある場合はバインドされており、それ以外の場合はフリーです。これをバインドする $\lambda x$ は、その上の最も近いものです。これは、新しいバインダーの F1 の [[境界変数|境界変数]]、および F2 の [[自由出現|自由出現]] です。

::: definition def:ulc-free-variables (自由変数)
項 $M$ の自由変数の集合 $\operatorname{FV}(M)$ は、$M$ の再帰によって定義されます。
$$ \operatorname{FV}(x) = \{ x \}, \qquad \operatorname{FV}(M N) = \operatorname{FV}(M) \cup \operatorname{FV}(N), \qquad \operatorname{FV}(\lambda x.M) = \operatorname{FV}(M) \setminus \{ x \}. $$
$M$ の期間は、$\operatorname{FV}(M) = \varnothing$ のときに終了します。
:::

::: lean def:ulc-free-variables
:::

@fig:ulc-tree、$\operatorname{FV}(\lambda y.yx) = \{ x \}$、$\operatorname{FV}(\lambda x.x(\lambda y.yx)z) = \{ z \}$の期間。変数は、1 つの項内で自由と束縛の両方で発生する可能性があります。$x(\lambda x.x)$ では、最初の $x$ は自由で、2 番目は束縛されています。

## バインドされた変数の名前変更

$\lambda x.x$ と $\lambda y.y$ という用語は異なるツリーですが、$\int_0^1 t^2 \, dt$ と $\int_0^1 s^2 \, ds$ が 1 つの数値であるため、両方とも恒等関数を示します。新しい名前が本体内に存在しない場合、バインドされた変数の名前を変更するのは安全です。 $M$ の $M\{y/x\}$ を書き、自由に出現する $x$ を $y$ に置き換えます。これは、名前を変更せずに、ある変数を別の変数に置き換えるだけです。

::: definition def:ulc-alpha (α当量)
関係 $M =_\alpha N$ は、$M$ のサイズに対する再帰によって定義されます。

1. 各変数 $x$ の $x =_\alpha x$。
2. $M =_\alpha M'$ および $N =_\alpha N'$ の場合は $M N =_\alpha M' N'$。
3. $M$ でも $N$ でも発生しない変数 $z$ の $M\{z/x\} =_\alpha N\{z/y\}$ の場合、$\lambda x.M =_\alpha \lambda y.N$。

$M =_\alpha N$の2項はα相当です。
:::

::: lean def:ulc-alpha
:::

項 3 では、両方のバインドされた変数の名前が 1 つの新しい変数 $z$ に変更された後の本体を比較します。名前が変更された本体は抽象化よりも小さいため、再帰は終了します。したがって、$\lambda x.x =_\alpha \lambda y.y$、および $\lambda x.\lambda y.x y =_\alpha \lambda y.\lambda x.y x$: 名前を $z$ に変更し、次に $w$ に変更すると、両方の側が $z w$ になります。ただし、名前が変更されたボディ $z y$ と $z z$ は異なるため、$\lambda x.x y \neq_\alpha \lambda y.y y$ となります。条項 3 では、$z$ の選択は重要ではありません。本体が 1 つの新しい変数に同意する場合、サイズに関する帰納法により、どちらの項にも出現しないすべての変数についても同意します。

::: proposition prop:ulc-alpha (α当量の性質)
1. 関係ＺＸＱ０ＱＸＺは、［［同値−同値関係］］である。
2. $M =_\alpha N$の場合は$\operatorname{FV}(M) = \operatorname{FV}(N)$。
3. 各項 $M$ および変数の各有限集合 $X$ に対して、項 $N =_\alpha M$ があり、その結合変数は互いにすべて異なり、$X$ の変数とも異なります。
:::

::: proof
1. 節 1 ～ 3 は対称であるため、反射性と対称性の後にサイズに関する帰納法が続きます。推移性については、$M =_\alpha N$ と $N =_\alpha P$ とし、$M$ のサイズを誘導します。節 3 では、3 つの項のいずれにも出現しない変数 $z$ を 1 つ選択します。選択は重要ではないため、これは両方のペアに役立ち、帰納仮説は名前が変更されたボディに結合されます。
2. $M$ のサイズの帰納法により。条項 3 では、$\operatorname{FV}(\lambda x.M) = \operatorname{FV}(M\{z/x\}) \setminus \{ z \}$ です。$z$ は $M$ には発生せず、同じことが $\lambda y.N$ にも当てはまります。帰納法仮説により $\operatorname{FV}(M\{z/x\}) = \operatorname{FV}(N\{z/y\})$ が得られます。
3. まず、$A =_\alpha B$ と変数 $v$ が $A$ にも $B$ にも発生しない場合、各変数 $u$ に対して $A\{v/u\} =_\alpha B\{v/u\}$ が発生します。証明は、$u$ および $v$ とは異なる節 3 の新しい変数を使用して、$A$ のサイズに関する帰納法によって行われます。次に、$M$ のサイズを推定します。変数にはバインドされた変数がありません。 $M = P Q$ の場合、帰納仮説により集合 $X$ に対して $P' =_\alpha P$ が得られ、次に $P'$ の変数が追加された $X$ に対して $Q' =_\alpha Q$ が得られ、節 2 により $P' Q' =_\alpha P Q$ が得られます。 $M = \lambda x.P$ の場合、$M$ にも $X$ にも出現しない変数 $z$ を取得します。変数のセットは無限であるため、1 つだけ存在します。項 $P\{z/x\}$ のサイズは $P$ であるため、帰納法仮説により $P' =_\alpha P\{z/x\}$ が得られ、その境界変数は互いに異なり、$X \cup \{ z \}$ とも異なります。次に、節 3 による $\lambda z.P' =_\alpha \lambda x.P$: どちらの項にも出現しない変数 $w$ について、この部分の先頭の事実により $P'\{w/z\} =_\alpha P\{z/x\}\{w/z\} = P\{w/x\}$ が得られます。
:::

::: lean prop:ulc-alpha
:::

以後、α相当項は同等として扱い、$M =_\alpha N$を$M = N$と書きます。 @prop:ulc-alpha のパート 3 では、Barendregt [@barendregt1984, Section 2.1] の規則に従います。有限個の項を含む証明または定義では、それらの束縛変数は互いに、また自由変数とは異なって選択されます。以下のすべての定義は、α 相当の項で α 相当の結果を与えるため、規則は安全です。 @sec:ulc-de-bruijn は、α に相当する項が同じになる表記によってこれを正確にします。

Lean はバインドされた名前を同様に扱います。その用語では、バインドされた変数の名前が印刷用のヒントとしてのみ保持されます (@sec:ulc-de-bruijn)。そのため、バインドされた名前が異なる 2 つの関数は同じ用語であり、`rfl` はそれらが等しいことを証明します。

```lean
example : (fun x : Nat => x) = (fun y : Nat => y) := rfl
example : (fun (f : Nat → Nat) (x : Nat) => f x) = (fun (g : Nat → Nat) (y : Nat) => g y) := rfl
```

Lean は両方の行をメッセージなしで受け入れます。

::: check chk:ulc-terms
1. $\lambda x y.x y x$ 内のすべての括弧に入れて、そのサイズを指定します。
2. $\operatorname{FV}(\lambda x.x y(\lambda y.y z))$ を見つけます。
3. $\lambda x.x y$と$\lambda y.y x$はα相当ですか？ $\lambda x.\lambda y.y$と$\lambda y.\lambda y.y$ですか?
:::
