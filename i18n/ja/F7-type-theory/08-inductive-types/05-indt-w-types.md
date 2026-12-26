---
title: 「Wタイプ」
---

Martin-Löf は、他の [@martinlof1984] を保持する誘導型を 1 つ発見しました。その値は十分に根拠のあるツリーです。ノードにはラベルが付けられ、そのラベルにはノードから出る分岐の数とそれらのインデックス付け方法が示されます。

::: definition def:indt-w-type (W型)
$A$ を型とし、$B : A \to \mathrm{Type}$ とします。 **W タイプ** $\mathrm{W}_{a : A}\,B\,a$ は、コンストラクターが 1 つの誘導型です。
$$ \mathrm{sup} : (a : A) \to (B\,a \to \mathrm{W}_{a : A}\,B\,a) \to \mathrm{W}_{a : A}\,B\,a. $$
値 $\mathrm{sup}\,a\,f$ は、ラベル $a$ と各 $b : B\,a$ のサブツリー $f\,b$ を持つノードです。空の $B\,a$ を持つラベル $a$ はリーフを作成します。
:::

::: lean def:indt-w-type
:::

ここで、$(a : A) \to \dots$ は、Lean表記における @def:dept-pi のΠ型 $\Pi a{:}A.\dots$ です。 $B\,a \to \mathrm{W}$ 型の $\mathrm{sup}$ の引数は厳密に正であり、その結果は $\mathrm{W}$ となるため、@def:indt-recursor のレシピが適用されます。 $\mathrm{W}_{a : A}\,B\,a$ の $\mathrm{W}$ では、再帰子とその ι ルールは次のようになります。
$$ \begin{aligned} \mathrm{W.rec} : {} & \{\mathrm{motive} : \mathrm{W} \to \mathrm{Sort}\,u\} \\ &\to \big((a : A) \to (f : B\,a \to \mathrm{W}) \to ((b : B\,a) \to \mathrm{motive}\,(f\,b)) \to \mathrm{motive}\,(\mathrm{sup}\,a\,f)\big) \\ &\to (t : \mathrm{W}) \to \mathrm{motive}\,t, \end{aligned} $$
$$ \mathrm{W.rec}\,s\,(\mathrm{sup}\,a\,f) \to s\,a\,f\,(\lambda b.\,\mathrm{W.rec}\,s\,(f\,b)). $$
これは Martin-Löf の消去法です。 Lean では、タイプは `β : α → Type` の場合は `WType β` で、コンストラクターは $\mathrm{sup}$ の場合は `WType.mk` です。

## 数字と木

自然数の場合、分岐なしの `zero` と分岐ありの `succ` の 2 つのラベルを取ります。 Mathlib では、それらは `WType.Natα` として、`WType.Natβ zero = Empty` および `WType.Natβ succ = Unit` となります。 @fig:indt-w-tree は 2 のツリーを描画します。

::: figure fig:indt-w-tree {fig=f7-indt-w-tree width=1.0}
Wツリーが2本。左側では、番号 2 は $\mathrm{sup}\,\mathrm{succ}\,(\lambda \_.\,\mathrm{sup}\,\mathrm{succ}\,(\lambda \_.\,\mathrm{sup}\,\mathrm{zero}\,e))$ で、$e$ は空の型からの関数です。右側には、ルート $5$、左側にリーフ、右側にノード $6$ を持つバイナリ ツリーがあり、ラベルは `Option Nat` で、ブランチは `Bool` でインデックス付けされています。
:::

::: proposition prop:indt-nat-w (ℕをWタイプとして)
$N = \mathrm{W}_{a : \mathrm{Nat}\alpha}\,\mathrm{Nat}\beta\,a$ とし、$\mathit{to} : \mathbb{N} \to N$ と $\mathit{from} : N \to \mathbb{N}$ を次のように定義します。
$$ \begin{gathered} \mathit{to}\,0 = \mathrm{sup}\,\mathrm{zero}\,e, \quad \mathit{to}\,(n + 1) = \mathrm{sup}\,\mathrm{succ}\,(\lambda \_.\,\mathit{to}\,n), \\ \mathit{from}\,(\mathrm{sup}\,\mathrm{zero}\,f) = 0, \quad \mathit{from}\,(\mathrm{sup}\,\mathrm{succ}\,f) = \mathit{from}\,(f\,()) + 1, \end{gathered} $$
$e : \mathrm{Empty} \to N$ では空の型の関数です。次に、すべての $n$ に対して $\mathit{from}\,(\mathit{to}\,n) = n$、すべての $w$ に対して機能拡張付き $\mathit{to}\,(\mathit{from}\,w) = w$ が適用されます。
:::

::: proof
マップ $\mathit{to}$ は `Nat.rec`、$\mathit{from}$ は `W.rec` で、ラベルにケース分析が付いているため、方程式は ι ステップになります。 $n$、$\mathit{from}\,(\mathit{to}\,(n+1)) = \mathit{from}\,(\mathit{to}\,n) + 1 = n + 1$ の誘導により。

もう一方の側では、命題に $N$ の再帰関数を使用します。 $\mathrm{sup}\,\mathrm{zero}\,f$ では、`Empty` の 2 つの関数があらゆる点で一致するため、関数拡張性によって $\mathit{to}\,0 = \mathrm{sup}\,\mathrm{zero}\,e$ および $e = f$ が得られます。 $\mathrm{sup}\,\mathrm{succ}\,f$ では、仮説は各 $b : \mathrm{Unit}$ の $\mathit{to}\,(\mathit{from}\,(f\,b)) = f\,b$ です。次に、$\mathit{to}\,(\mathit{from}\,(\mathrm{sup}\,\mathrm{succ}\,f)) = \mathrm{sup}\,\mathrm{succ}\,(\lambda \_.\,\mathit{to}\,(\mathit{from}\,(f\,())))$ ですが、その関数は $()$ という点で $f$ と一致するため、関数拡張性により $f$ と等しくなります。
:::

::: lean prop:indt-nat-w
:::

Mathlib には、`WType.ofNat` および `WType.toNat` としてのマップと、`WType.equivNat` としての等価性があります。リストは `Option α` というラベルが付いたツリーです。`none` には枝がなく、`some a` には枝があります。バイナリ ツリーには同じラベルがあり、`some a` に 2 つの分岐があり、`Bool` によってインデックスが付けられます。

```lean
example : WType.toNat (WType.ofNat 3) = 3 := rfl
#check WType.equivNat   -- WType.equivNat : WType WType.Natβ ≃ ℕ

def TreeB (α : Type) : Option α → Type
  | none => Empty
  | some _ => Bool
abbrev WTree (α : Type) := WType (TreeB α)
def WTree.leaf {α : Type} : WTree α := ⟨none, Empty.elim⟩
def WTree.node {α : Type} (l : WTree α) (a : α) (r : WTree α) : WTree α :=
  ⟨some a, fun b : Bool => cond b r l⟩
theorem leaf_eq {α : Type} (f : TreeB α none → WTree α) : (⟨none, f⟩ : WTree α) = WTree.leaf := by
  congr
  funext e
  exact e.elim
#print axioms leaf_eq   -- 'leaf_eq' depends on axioms: [Quot.sound]
```

定理 `leaf_eq` は、葉が 1 枚あることを示しており、その証明には、Leanが `funext` を証明する公理である `Quot.sound` が使用されます。

## 最初の代数

木に依存しない動機を持つ W 型のリカーサーはフォールドです。これは、ラベルとブランチの値から値を構築する方法を、すべてのツリー上の関数に変換します。フォールド方程式に従う唯一のツリーです。以下では、$\Sigma_{a : A}\,X$ は @def:dept-sigma のΣ型 $\Sigma a{:}A.X$ であり、そのペアを $\langle a, r \rangle$ と書きます。

::: theorem thm:indt-w-initial (Wタイプはイニシャル)
$C$ を型とし、$c : (\Sigma_{a : A}\,(B\,a \to C)) \to C$ とします。すると、$h = \mathrm{W.rec}\,(\lambda a\,f\,r.\,c\,\langle a, r \rangle) : \mathrm{W} \to C$ は満たされます。
$$ h\,(\mathrm{sup}\,a\,f) = c\,\langle a, h \circ f \rangle $$
すべての $a$ および $f$ に対して、定義上の同等性として。関数拡張性により、同じ方程式を満たす各 $k : \mathrm{W} \to C$ は、すべてのツリーで $h$ と等しくなります。
:::

::: proof
ι ルールにより、$h\,(\mathrm{sup}\,a\,f) \to c\,\langle a, \lambda b.\,h\,(f\,b) \rangle$、$\lambda b.\,h\,(f\,b)$ は $h \circ f$ となります。一意性については、$t$ の帰納法により $k\,t = h\,t$ を証明します。 $\mathrm{sup}\,a\,f$ では、仮説により各 $b : B\,a$ に対して $k\,(f\,b) = h\,(f\,b)$ が与えられるため、関数拡張性により $k \circ f = h \circ f$ が得られます。
$$ k\,(\mathrm{sup}\,a\,f) = c\,\langle a, k \circ f \rangle = c\,\langle a, h \circ f \rangle = h\,(\mathrm{sup}\,a\,f). $$
:::

::: lean thm:indt-w-initial
:::

したがって、$\mathrm{sup}$ は、$\mathrm{W}$ を関手 $X \mapsto \Sigma_{a : A}\,(B\,a \to X)$ の初期代数にします。Leanは `WType.elim C c` として $h$ を持ち、`WType.equivSigma` は $\mathrm{W} \simeq \Sigma_{a : A}\,(B\,a \to \mathrm{W})$ を与え、その逆は $\mathrm{sup}$ になります。

## Wタイプとはどのタイプですか

インデックスのない宣言を考えます。この宣言では、各再帰引数が $(\vec{y} : \vec{B}) \to T\,\vec{p}$ 型を持ち、引数の型が再帰引数を使用しません。ラベルは非再帰引数の値を持つコンストラクター $c_j$ で、その分岐は $\vec{y}$ の値を持つ再帰引数 $l$ ($r = 0$ の場合は $\mathrm{Unit}$) です。

W 型のリカーサは、定義上 ι ルールが適用される $T$ にフォールドを与えますが、帰納原理には関数の拡張性が必要であり、これによりすべてのツリー $\mathrm{sup}\,\mathrm{zero}\,f$ がエンコードされたゼロに等しくなります。この場合、エンコーディングは @prop:indt-nat-w のように同等になります。ファミリには、各インデックスにラベルが付いているインデックス付きの W タイプが必要です。これらの理由から、Lean、Coq、および Agda は帰納的宣言を基本とし、`WType` を帰納的タイプの 1 つとして保持します。

::: check chk:indt-w
1. どのラベルとどのタイプの分岐が `α` 上のリストを W タイプにしますか?
2. `WType.ofNat 0` はどの木ですか?
:::
