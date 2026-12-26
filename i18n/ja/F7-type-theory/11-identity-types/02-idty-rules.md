---
title: 「アイデンティティのタイプ」
---

Martin-Löf は、アイデンティティ タイプに、形成、導入、消去、計算 [@martinlof1984] という 4 つのルールを与えました。これらは 1 つのコンストラクターを持つ帰納族のルールであり、手作業で記述されます。

::: definition def:idty-identity (アイデンティティの種類)
$\Gamma \vdash A : \mathrm{Type}$ にしましょう。 **アイデンティティ タイプ** $\mathrm{Id}_A(a, b)$ は、ルールのあるタイプです。
$$ \dfrac{\Gamma \vdash a : A \quad \Gamma \vdash b : A}{\Gamma \vdash \mathrm{Id}_A(a, b) : \mathrm{Type}}\ \mathrm{IdF} \qquad \dfrac{\Gamma \vdash a : A}{\Gamma \vdash \mathrm{refl}_a : \mathrm{Id}_A(a, a)}\ \mathrm{IdI} $$
項 $p : \mathrm{Id}_A(a, b)$ は方程式の証明、つまり $a$ から $b$ へのパスであり、$\mathrm{refl}_a$ は反射性パスです。
:::

::: lean def:idty-identity
:::

消去ルールはパスの使用方法を示します。その動機は、両端点とパスの両方に依存する可能性があるファミリー $C$ です。

::: definition def:idty-j (エリミネーターJ)
$\Gamma, x : A, y : A, p : \mathrm{Id}_A(x, y) \vdash C : \mathrm{Type}$ とし、$\Gamma, x : A \vdash c : C[x, y, p := x, x, \mathrm{refl}_x]$ とします。それから
$$ \dfrac{\Gamma \vdash a : A \quad \Gamma \vdash b : A \quad \Gamma \vdash q : \mathrm{Id}_A(a, b)}{\Gamma \vdash \mathrm{J}_C(c, a, b, q) : C[x, y, p := a, b, q]}\ \mathrm{IdE} $$
計算ルール $\mathrm{J}_C(c, a, a, \mathrm{refl}_a) \to c[x := a]$ を使用します。一つの定数として、
$$ \begin{aligned} \mathrm{J} : {} & \Pi A{:}\mathrm{Type}.\,\Pi C{:}(\Pi x\,y{:}A.\,\mathrm{Id}_A(x, y) \to \mathrm{Type}). \\ &(\Pi x{:}A.\,C\,x\,x\,\mathrm{refl}_x) \to \Pi x\,y{:}A.\,\Pi p{:}\mathrm{Id}_A(x, y).\,C\,x\,y\,p. \end{aligned} $$
:::

::: lean def:idty-j
:::

証明ルールとして読むと、J は次のように述べています。すべての $x$、$y$、および $x$ から $y$ までのすべてのパス $p$ について $C\,x\,y\,p$ を証明するには、各 $x$ について $C\,x\,x\,\mathrm{refl}_x$ を証明するだけで十分です。このルールは **パス誘導** です。 1つの場合の自然数の帰納法に似ており、計算規則はそのιステップです。 @fig:idty-j はアイデアを描きます。自由な終点を持つパスは、一定のパスになるまでそれ自体に沿って引き戻すことができ、プロパティもそれに伴って移動します。

::: figure fig:idty-j {fig=f7-idty-j width=1.0}
パス誘導。左側には、証明するプロパティ $C\,x\,y\,p$ を持つ、ポイント $x$ と自由端点 $y$ へのパス $p$ があります。中央では、終点が $p$ に沿って後方にスライドし、それに伴ってパスも縮小します。右側では、$y$ が $x$ に到達し、$p$ が $\mathrm{refl}_x$ になりました。ここで、プロパティは、J が要求するケース $c\,x$ です。 2 つの終点が両方とも固定されているパスは、この方法で引き戻すことはできません。
:::

この図は、経路誘導では得られないものについても示しています。パスの両方の終点が動機 $C\,x\,y\,p$ 内で移動するか、少なくとも $y$ が移動します。両端が $a$ に固定されたループ $p : \mathrm{Id}_A(a, a)$ は、動機が $y$ を $a$ に固定する必要があるため、引き戻すことはできません。したがって、J は各ループが $\mathrm{refl}_a$ に等しいことを証明しません。セクション 11.4 でこれを正確に説明します。

ルールには 2 番目の形式があり、1 つの終点が固定されています。 $a : A$ を修正し、動機を $C : \Pi y{:}A.\,\mathrm{Id}_A(a, y) \to \mathrm{Type}$ にします。ベースパス帰納法では、$c : C\,a\,\mathrm{refl}_a$ から、同じ計算ルールを使用して、すべての $y$ および $p : \mathrm{Id}_A(a, y)$ に対して $C\,y\,p$ の項が得られます。これは、@def:indt-recursor の意味での帰納ファミリー `inductive Id (α : Type) (x : α) : α → Type | refl : Id α x x` のリカーサーであり、$a$ がパラメーター、$y$ がインデックスです。基底なし J は基底形式からすぐに続きます。$x$ の点に動機として $C\,x$ を置きます。他の方向も当てはまり、@rem:idty-based はより大きな宇宙を使用する短い証明を示します。

::: remark rem:idty-based (J からのベースのフォーム)
$D\,x\,y\,p$ をタイプ $\Pi C{:}(\Pi z{:}A.\,\mathrm{Id}_A(x, z) \to \mathrm{Type}).\,C\,x\,\mathrm{refl}_x \to C\,y\,p$、および $d\,x = \lambda C\,c.\,c$ ($D\,x\,x\,\mathrm{refl}_x$ の項) とします。そして、$C$ と $c$ に適用される $\mathrm{J}_D(d, a, b, q)$ は、基底パス帰納法が求める項であり、J の計算規則がその計算規則を与えます。ファミリ $D$ は、すべてのファミリ $C$ を $\mathrm{Type}$ に定量化するため、$D$ は $\mathrm{Type}\,1$ に存在し、J は $\mathrm{Type}\,1$ に消去する必要があります。 HoTT 本では、セクション 1.12 [@hottbook2013] でこの証明を示しています。
:::

Leanの `Eq.rec` がベースの形式で、動機はあらゆる種類の $\mathrm{Sort}\,u$ にあります。 `Eq` は `Prop` に存在するため、`Type` への動機は `Prop` からの大幅な削除です。 `Eq` にはパラメーター以外の引数を持たないコンストラクターが 1 つあるため、Leanでは `Eq` に対してこれが許可されます。これについては第 10 章で検討するルールです。したがって、Leanは、計算ルール `Eq.rec c (Eq.refl a) ≡ c` を ι ステップとして、そのベース形式に J を持ちます。

## カーネル内の J

第 9 章のカーネルは、上記の `Id` の宣言をすでに受け入れています。そのリカーサ `Id.rec.{1}` は、`Type` への動機を持つパス誘導に基づいており、この章のパスに対するすべての操作はその上の定義です。

::: algorithm alg:idty-j (The identity type and J in the kernel) {lean="none: the kernel of Chapter 9 has no inductive declarations, so Id and its recursor cannot be checked by it"}
入力: @alg:cic-kernel と `Nat` および `Bool` の環境。出力: `Id` を含む環境、そのリカーサー、および定義 `J` がそれぞれチェックされます。

1. `Id`の宣言を追加します。カーネルは、@def:cic-inductive の 5 つの条件をチェックし、型をフォーマー、コンストラクターを `Id.refl`、リカーサーを `Id.rec.{u}` にします。
2. $\mathrm{J}\,\alpha\,C\,c\,x\,y\,p$ を $\mathrm{Id.rec}.\{1\}\,\alpha\,x\,(\lambda z\,q.\,C\,x\,z\,q)\,(c\,x)\,y\,p$ として定義し、この本体を @def:idty-j のタイプと照合します。
3. パス誘導による後の各定義についても、同じ方法でその本体をその型に対してチェックします。
:::

コマンド `idty -env` はアルゴリズムを実行します。その出力には、`Nat` と `Bool` がリストされ、次にカーネル表記のこれらの行、その後の定義 `sym`、`trans`、`ap`、および `transport` がリストされます。

```text
inductive Id : Π(α : Type). α → α → Type
  constructor Id.refl : Π(α : Type). Π(x : α). Id α x x
  recursor Id.rec.{1} : Π(α : Type). Π(x : α). Π(motive : Π(a : α). Id α x a → Type). motive x (Id.refl α x) → Π(a : α). Π(t : Id α x a). motive a t
def J : Π(α : Type). Π(C : Π(x : α). Π(y : α). Id α x y → Type). (Π(x : α). C x x (Id.refl α x)) → Π(x : α). Π(y : α). Π(p : Id α x y). C x y p
```

リカーサはベースの形式で、`x` がパラメータ、エンドポイント `a` が動機のインデックスです。ステップ 2 の `J` のチェックには 1 つの変換が必要です。`c x` の型は `C x x (Id.refl α x)` であり、小前提は `(λz q. C x z q) x (Id.refl α x)` 型を持つ必要があり、2 つの β ステップは同じ項になります。計算ルールはカーネルの ι ステップです。コマンド `idty -whnf` は、閉じた項 `transport Nat (λ(_ : Nat). Bool) 2 2 (Id.refl Nat 2) Bool.true` 上でそれを表示し、その弱い頭部正規形とステップを出力します。

```text
Bool.true
δ transport, β, β, β, β, β, β, ι Id.rec
```

ここで、`transport` は次のセクションの @def:idty-transport の定義です。 1 つの δ ステップがそれを展開し、6 つの β ステップがその 6 つの引数を本体に与え、`Id.rec` の 1 つの ι ステップがコンストラクター `Id.refl` と出会います。

::: check chk:idty-rules
1. $\Pi x\,y{:}A.\,\mathrm{Id}_A(x, y) \to \mathrm{Id}_A(y, x)$を証明するJの動機$C$を書きます。
2. `Id` の宣言が、`Eq` のように `Prop` ではなく、カーネル内の `Type` に存在するのはなぜですか?
:::
