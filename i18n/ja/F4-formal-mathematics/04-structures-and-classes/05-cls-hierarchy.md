---
title: 代数階層
---

A1 は、ベクトル空間とフィールドを、それぞれ演算と公理を含むセットとして定義しました。基や環にもそのような定義があります。 Mathlib はこれらの構造のそれぞれをクラスとして定義し、`extends` を使用して小さなクラスから大きなクラスを構築します。このセクションでは、これらのクラスのいくつかを読み取り、そのインスタンスを作成する方法を示します。

## 授業を読む

コマンド `#print` は、クラス (その親、そのフィールド、およびそのコンストラクター) を表示します。半群は結合乗算を備えた型です。

```lean
#print Semigroup
```

```text
class Semigroup.{u_2} (G : Type u_2) : Type u_2
number of parameters: 1
parents:
  Semigroup.toMul : Mul G
fields:
  Mul.mul : G → G → G
  Semigroup.mul_assoc : ∀ (a b c : G), a * b * c = a * (b * c)
constructor:
  Semigroup.mk.{u_2} {G : Type u_2} [toMul : Mul G] (mul_assoc : ∀ (a b c : G), a * b * c = a * (b * c)) : Semigroup G
field notation resolution order:
  Semigroup, Mul
```

親 `Mul G` は演算を保持し、`Semigroup` は 1 つの公理を追加します。射影 `Semigroup.toMul` はインスタンスであるため、各半群はインスタンス検索による乗算を行います。モノイドには、親 `One`、`Mul`、`Semigroup`、`MulOneClass`、`NPow` と 8 つのフィールドがあります。群はモノイドを逆関数で拡張します。

```lean
#check @Group.mk
```

```text
@Group.mk : {G : Type u_1} → [toDivInvMonoid : DivInvMonoid G] → (∀ (a : G), a⁻¹ * a = 1) → Group G
```

グループを作成するには、逆関数と除算を備えたモノイドである `DivInvMonoid` と、逆関数は左逆関数という 1 つの公理を与えます。クラス `Field` には、`Zero.zero` から有理数からのキャストの公理まで、54 のフィールドがあります。 54 のフィールドを手作業で与える人はいません。大きなクラスは小さなインスタンスから作成され、ほとんどのフィールドにはデフォルトで値が設定されます。

::: definition def:cls-algebraic-hierarchy (Algebraic hierarchy) {lean="none: a family of classes of Mathlib, not one declaration"}
Mathlib の **代数階層** は、`Monoid`、`Group`、`Ring`、`Field`、`Module` などの代数クラスのファミリーです。各クラスは他のクラスを拡張し、親への各投影はインスタンスです。したがって、クラスのインスタンスは、その上の各クラスのインスタンスを与えます。
:::

階層はツリーではなくグラフです。環は半環と加法基を拡張し、体は可換環と分割環を拡張します。 @fig:cls-opening はその一部を示しました。セクション 4.4 のダイヤモンドは 2 つの道が交わる場所から来ています。

## グループを作る

`Group` のコンストラクターは、割り算と累乗を要求するため、A1 の公理以上のものを要求します。 Mathlib には、公理の短いリストからインスタンスを作成する関数があります。 `Group.ofLeftAxioms` は、次の 3 つの公理を使用して、乗算、逆数、および 1 を受け取ります。

```lean
#check @Group.ofLeftAxioms
```

```text
@Group.ofLeftAxioms : {G : Type u_1} →
  [inst : Mul G] →
    [inst_1 : Inv G] →
      [inst_2 : One G] →
        (∀ (a b c : G), a * b * c = a * (b * c)) → (∀ (a : G), 1 * a = a) → (∀ (a : G), a⁻¹ * a = 1) → Group G
```

これらの公理は、1 とその逆を左側にのみ配置します。法律 $a \cdot 1 = a$ および $a \cdot a^{-1} = 1$ はそれらから派生しており、`Group.ofLeftAxioms` にはその証明が含まれています。これにより、モノイドは各要素が左逆元を持つときにグループになります。

::: proposition prop:cls-group-from-monoid (A monoid with left inverses is a group) {lean="none: a definition of the text, F4.groupOfMonoid"}
$G$ をモノイドとし、$i : G \to G$ を各 $a$ の $i(a) \cdot a = 1$ を持つ関数とします。次に、$G$ とその逆の $i$ がグループになります。
:::

::: proof
```lean
namespace F4
@[instance_reducible]
def groupOfMonoid {G : Type} [Monoid G] (inv : G → G) (h : ∀ a : G, inv a * a = 1) : Group G :=
  letI : Inv G := ⟨inv⟩
  Group.ofLeftAxioms mul_assoc one_mul h
end F4
```

`letI` 行は、用語の残りの部分で `inv` を `Inv G` のインスタンスにするため、3 番目の公理の型の `a⁻¹` は `inv a` を意味します。公理はモノイドの `mul_assoc` と `one_mul`、および仮説 `h` です。
:::

属性 `@[instance_reducible]` は、インスタンスを展開するときにインスタンス検索中に定義を展開する可能性があることを Lean に伝えます。これがなければ、クラス型の定義は半還元可能であるとLeanは警告します。 `groupOfMonoid` などの定義はそれ自体はインスタンスではないため、`letI` とともに使用するか、`instance` 宣言で使用します。 @exr:cls-zmod5 はこのようにして 5 つの要素のグループを作成し、各公理は `decide` によって証明されます。

## ベクトル空間

A1 は、ベクトル空間を加算、スカラー倍算、および 8 つの公理 (@def:vector-space) を備えた集合 $V$ として定義し、スカラーが任意の体 (@def:field) から取得されるようにします。 Mathlib には `VectorSpace` クラスがありません。これには、半環 `R` と可換加法モノイド `M` の `Module R M` があります。

```lean
#print Module
```

```text
class Module.{u, v} (R : Type u) (M : Type v) [Semiring R] [AddCommMonoid M] : Type (max u v)
number of parameters: 4
parents:
  Module.toDistribMulAction : DistribMulAction R M
fields:
  SMul.smul : R → M → M
  SemigroupAction.mul_smul : ∀ (x y : R) (b : M), (x * y) • b = x • y • b
  MulAction.one_smul : ∀ (b : M), 1 • b = b
  DistribMulAction.smul_zero : ∀ (a : R), a • 0 = 0
  DistribMulAction.smul_add : ∀ (a : R) (x y : M), a • (x + y) = a • x + a • y
  Module.add_smul : ∀ (r s : R) (x : M), (r + s) • x = r • x + s • x
  Module.zero_smul : ∀ (x : M), 0 • x = 0
constructor:
  Module.mk.{u, v} {R : Type u} {M : Type v} [Semiring R] [AddCommMonoid M] [toDistribMulAction : DistribMulAction R M]
    (add_smul : ∀ (r s : R) (x : M), (r + s) • x = r • x + s • x) (zero_smul : ∀ (x : M), 0 • x = 0) : Module R M
field notation resolution order:
  Module, DistribMulAction, MulAction, SemigroupAction, SMul
```

このクラスはフィールドやグループを要求しません。同じクラスは、`ℤ` 上のモジュールとしてのアーベル群など、リング上のモジュールとベクトル空間を提供します。フィールド `K` 上のベクトル空間は `[Field K] [AddCommGroup V] [Module K V]` と書きます。つまり、1 つの定義の代わりに 3 つのインスタンス引数が使用されます。

::: proposition prop:cls-module-is-vector-space (A module over a field is a vector space) {lean="none: eight lemmas of Mathlib, not one declaration"}
$K$ をフィールド、$V$ を加法可換群、`Module K V` をインスタンスとする。次に、スカラー乗算 `•` を備えた $V$ は、@sec:other-fields と同様に $K$ にスカラーが含まれる @def:vector-space の 8 つの公理を満たします。
:::

::: proof
各公理は Mathlib の補題であり、インスタンス検索は `V` に適用されます。

```lean
section
variable {K V : Type} [Field K] [AddCommGroup V] [Module K V]
example (u v : V) : u + v = v + u := add_comm u v
example (u v w : V) : u + v + w = u + (v + w) := add_assoc u v w
example (v : V) : v + 0 = v := add_zero v
example (v : V) : v + -v = 0 := add_neg_cancel v
example (v : V) : (1 : K) • v = v := one_smul K v
example (a b : K) (v : V) : (a * b) • v = a • b • v := mul_smul a b v
example (a : K) (u v : V) : a • (u + v) = a • u + a • v := smul_add a u v
example (a b : K) (v : V) : (a + b) • v = a • v + b • v := add_smul a b v
end
```

最初の 4 つは `AddCommGroup V` からのもので、最後の 4 つは `Module K V` からのものです。
:::

補題 `add_comm` は加法的可換マグマごとに記述され、`smul_add` は分配的スカラー作用を持つタイプごとに記述されます。インスタンス検索では、`AddCommGroup V` からこれらの小さなクラスまでのパスが見つかります。補助定理は、必要な最小クラスについて一度証明され、それがその下の各クラスに適用されることが証明されています。これが、階層に多数の小さなクラスが存在する理由です。

::: check chk:cls-hierarchy
1. どのフィールドを `Group.mk` に指定する必要がありますか?
2. Mathlib には `Module` があり、ベクトル空間のクラスがないのはなぜですか?
3. 補題 `add_comm` には `AddCommMagma` が必要です。 Lean はベクトル空間 `V` の値をどのように見つけますか?
:::
